package service

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrNoUpdateAvailable          = infraerrors.Conflict("ALREADY_UP_TO_DATE", "no update available; current version is latest")
	ErrUpdateBlocked              = infraerrors.Conflict("UPDATE_BLOCKED", "需要可写的 Linux 二开正式版安装目录才能执行此操作")
	ErrRollbackVersionNotAllowed  = infraerrors.BadRequest("ROLLBACK_VERSION_NOT_ALLOWED", "version is not in the allowed rollback list")
	ErrContainerUpdateUnsupported = infraerrors.BadRequest("CONTAINER_UPDATE_UNSUPPORTED", "当前为容器化部署，无法在容器内在线替换程序，请使用 Linux 独立安装版")
	containerizedRuntimeDetector  = detectContainerizedRuntime
)

const (
	updateCacheTTL = 1200 // 20 minutes

	// Security: max download size (500MB)
	maxDownloadSize = 500 * 1024 * 1024

	// Rollback: expose at most the 3 most recent versions older than current
	maxRollbackVersions = 3
)

// UpdateCache defines cache operations for update service
type UpdateCache interface {
	GetUpdateInfo(ctx context.Context) (string, error)
	SetUpdateInfo(ctx context.Context, data string, ttl time.Duration) error
}

// GitHubReleaseClient 获取 GitHub release 信息的接口
type GitHubReleaseClient interface {
	FetchLatestRelease(ctx context.Context, repo string) (*GitHubRelease, error)
	FetchRecentReleases(ctx context.Context, repo string, perPage int) ([]*GitHubRelease, error)
	DownloadFile(ctx context.Context, url, dest string, maxSize int64) error
	FetchChecksumFile(ctx context.Context, url string) ([]byte, error)
}

// UpdateService handles software updates
type UpdateService struct {
	rd             *rdInstallation
	review         releaseReviewCache
	cache          UpdateCache
	githubClient   GitHubReleaseClient
	currentVersion string
	buildType      string // "source" for manual builds, "release" for CI builds
}

// NewUpdateService creates a new UpdateService
func NewUpdateService(cache UpdateCache, githubClient GitHubReleaseClient, version, buildType string) *UpdateService {
	return &UpdateService{
		rd: newRDInstallation(), cache: cache, githubClient: githubClient,
		currentVersion: version, buildType: buildType,
	}
}

// UpdateInfo contains update information
type UpdateInfo struct {
	ReleaseReview      *ReleaseReview `json:"release_review,omitempty"`
	ReviewUnavailable  bool           `json:"review_unavailable,omitempty"`
	NoRelease          bool           `json:"no_release,omitempty"`
	ReleaseFingerprint string         `json:"release_fingerprint,omitempty"`
	PendingVersion     string         `json:"pending_version,omitempty"`
	BackupAvailable    bool           `json:"backup_available,omitempty"`
	ReleaseChannel     string         `json:"release_channel,omitempty"`
	BlockedReason      string         `json:"blocked_reason,omitempty"`
	CurrentVersion     string         `json:"current_version"`
	LatestVersion      string         `json:"latest_version"`
	TargetVersion      string         `json:"target_version,omitempty"`
	HasUpdate          bool           `json:"has_update"`

	ReleaseInfo *ReleaseInfo `json:"release_info,omitempty"`
	Cached      bool         `json:"cached"`
	Warning     string       `json:"warning,omitempty"`
	BuildType   string       `json:"build_type"` // "source" or "release"

}

// ReleaseInfo contains GitHub release details
type ReleaseInfo struct {
	Name        string `json:"name"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
	HTMLURL     string `json:"html_url"`
}

// GitHubRelease represents GitHub API response
type GitHubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	PublishedAt string        `json:"published_at"`
	HTMLURL     string        `json:"html_url"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	Assets      []GitHubAsset `json:"assets"`
}

// RollbackVersion describes a release version the system can roll back to
type RollbackVersion struct {
	Fingerprint string `json:"fingerprint"`
	Version     string `json:"version"` // without "v" prefix, e.g. "0.1.146"
	PublishedAt string `json:"published_at"`
	HTMLURL     string `json:"html_url"`
}

type GitHubAsset struct {
	ID                 int64  `json:"id"`
	Digest             string `json:"digest"`
	State              string `json:"state"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// Only metadata is cached. A pending installation must be detected on every request.
func (s *UpdateService) CheckUpdate(ctx context.Context, force bool) (*UpdateInfo, error) {
	return s.checkRD(ctx, force)
}

// CheckInstallSupport also protects direct API calls from source and container builds.
func (s *UpdateService) CheckInstallSupport() error {
	if containerizedRuntimeDetector() {
		return ErrContainerUpdateUnsupported
	}
	if s.buildType != "release" || !rdVersion(s.currentVersion) || !s.rd.supportedArch() ||
		s.rd.path == "" || s.rd.running == nil {
		return ErrUpdateBlocked
	}
	return nil
}

type updateExpectation struct{ version, fingerprint string }

// WithUpdateExpectation binds a click to the displayed target. The server
// still independently selects the version on every execution.
func WithUpdateExpectation(ctx context.Context, version, fingerprint string) context.Context {
	return context.WithValue(ctx, updateExpectation{}, updateExpectation{version, fingerprint})
}

func (s *UpdateService) PerformUpdate(ctx context.Context) error {
	if err := s.CheckInstallSupport(); err != nil {
		return err
	}
	return s.installRDUpdate(ctx)
}

func (s *UpdateService) Rollback(ctx context.Context, expected BackupExpectation) error {
	if err := s.CheckInstallSupport(); err != nil {
		return err
	}
	return s.restoreRDBackup(ctx, expected)
}

func (s *UpdateService) ListRollbackVersions(ctx context.Context) ([]RollbackVersion, error) {
	if err := s.CheckInstallSupport(); err != nil {
		return nil, err
	}
	return s.rdRollbackList(ctx)
}

func (s *UpdateService) RollbackToVersion(ctx context.Context, version string) error {
	if err := s.CheckInstallSupport(); err != nil {
		return err
	}
	target := strings.TrimPrefix(strings.TrimSpace(version), "v")
	choices, err := s.rdCandidates(ctx, true)
	if err != nil {
		return err
	}
	for _, r := range choices {
		if r.Version == target {
			if expected, ok := ctx.Value(updateExpectation{}).(updateExpectation); ok &&
				(expected.version != target || expected.fingerprint != r.fingerprint()) {
				return ErrRollbackChanged
			}
			return s.applyRD(ctx, r)
		}
	}
	return ErrRollbackVersionNotAllowed
}

func verifyChecksumData(filePath string, checksumData []byte) error {
	// Calculate file hash
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	actualHash := hex.EncodeToString(h.Sum(nil))

	// Find expected hash in checksums file
	fileName := filepath.Base(filePath)
	scanner := bufio.NewScanner(strings.NewReader(string(checksumData)))
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 2 && parts[1] == fileName {
			if parts[0] == actualHash {
				return nil
			}
			return fmt.Errorf("checksum mismatch: expected %s, got %s", parts[0], actualHash)
		}
	}

	return fmt.Errorf("checksum not found for %s", fileName)
}

func (s *UpdateService) extractBinary(archivePath, destPath string) error {
	if strings.HasSuffix(strings.ToLower(archivePath), ".zip") {
		return s.extractZipBinary(archivePath, destPath)
	}

	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	var reader io.Reader = f

	// Handle gzip compression
	if strings.HasSuffix(archivePath, ".gz") || strings.HasSuffix(archivePath, ".tar.gz") || strings.HasSuffix(archivePath, ".tgz") {
		gzr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer func() { _ = gzr.Close() }()
		reader = gzr
	}

	// Handle tar archive
	if strings.Contains(archivePath, ".tar") {
		tr := tar.NewReader(reader)
		for {
			hdr, err := tr.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}

			// SECURITY: Prevent Zip Slip / Path Traversal attack
			// Only allow files with safe base names, no directory traversal
			baseName := filepath.Base(hdr.Name)

			// Check for path traversal attempts
			if strings.Contains(hdr.Name, "..") {
				return fmt.Errorf("path traversal attempt detected: %s", hdr.Name)
			}

			// Validate the entry is a regular file
			if hdr.Typeflag != tar.TypeReg {
				continue // Skip directories and special files
			}

			// Only extract the specific binary we need
			if baseName == "sub2api" || baseName == "sub2api.exe" {
				// Additional security: limit file size (max 500MB)
				const maxBinarySize = 500 * 1024 * 1024
				if hdr.Size > maxBinarySize {
					return fmt.Errorf("binary too large: %d bytes (max %d)", hdr.Size, maxBinarySize)
				}

				out, err := os.Create(destPath)
				if err != nil {
					return err
				}

				// Use LimitReader to prevent decompression bombs
				limited := io.LimitReader(tr, maxBinarySize)
				if _, err := io.Copy(out, limited); err != nil {
					_ = out.Close()
					return err
				}
				if err := out.Close(); err != nil {
					return err
				}
				return nil
			}
		}
		return fmt.Errorf("binary not found in archive")
	}

	// Direct copy for non-tar files (with size limit)
	const maxBinarySize = 500 * 1024 * 1024
	out, err := os.Create(destPath)
	if err != nil {
		return err
	}

	limited := io.LimitReader(reader, maxBinarySize)
	if _, err := io.Copy(out, limited); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func (s *UpdateService) extractZipBinary(archivePath, destPath string) error {
	archive, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = archive.Close() }()

	const maxBinarySize = 500 * 1024 * 1024
	for _, entry := range archive.File {
		entryName := strings.ReplaceAll(entry.Name, "\\", "/")
		if strings.Contains(entryName, "..") {
			return fmt.Errorf("path traversal attempt detected: %s", entry.Name)
		}

		if entry.FileInfo().IsDir() || entry.Mode()&os.ModeSymlink != 0 {
			continue
		}
		baseName := path.Base(entryName)
		if baseName != "sub2api" && baseName != "sub2api.exe" {
			continue
		}
		if entry.UncompressedSize64 > maxBinarySize {
			return fmt.Errorf("binary too large: %d bytes (max %d)", entry.UncompressedSize64, maxBinarySize)
		}

		reader, err := entry.Open()
		if err != nil {
			return err
		}
		out, err := os.Create(destPath)
		if err != nil {
			_ = reader.Close()
			return err
		}
		written, copyErr := io.Copy(out, io.LimitReader(reader, maxBinarySize+1))
		closeReaderErr := reader.Close()
		closeOutErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		if closeReaderErr != nil {
			return closeReaderErr
		}
		if closeOutErr != nil {
			return closeOutErr
		}
		if written > maxBinarySize {
			return fmt.Errorf("binary too large: %d bytes (max %d)", written, maxBinarySize)
		}
		return nil
	}

	return fmt.Errorf("binary not found in archive")
}

func detectContainerizedRuntime() bool {
	if runtime.GOOS == "windows" {
		return false
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return true
	}

	cgroup, err := os.ReadFile("/proc/1/cgroup")
	if err != nil {
		return false
	}
	cgroupText := strings.ToLower(string(cgroup))
	for _, marker := range []string{"docker", "containerd", "kubepods", "crio", "libpod", "podman"} {
		if strings.Contains(cgroupText, marker) {
			return true
		}
	}
	return false
}
