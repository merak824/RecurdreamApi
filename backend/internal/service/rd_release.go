package service

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/sysutil"
	"github.com/Wei-Shaw/sub2api/internal/releaseversion"
)

// RD releases are a separate channel. A plain upstream archive would discard customizations.
const RDReleaseRepo = "merak824/RecurdreamApi"
const rdTagPrefix = "rd/v"

type rdInstallation struct {
	path    string
	running os.FileInfo
	arch    string
}

func newRDInstallation() *rdInstallation {
	inst := &rdInstallation{arch: runtime.GOARCH}
	// Installation must never fall back to stopping an unsupervised process.
	if runtime.GOOS != "linux" || !sysutil.HasSupervisorReload() {
		return inst
	}
	path, err := sysutil.TargetExecutableFile("")
	if err == nil {
		inst.path = path
		inst.running, _ = os.Stat("/proc/self/exe")
	}
	return inst
}

type rdRelease struct {
	Version   string
	Info      ReleaseInfo
	Archive   GitHubAsset
	Checksums GitHubAsset
}

func (r rdRelease) fingerprint() string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%s:%d:%s:%d:%s", r.Version, r.Archive.ID, r.Archive.Digest, r.Checksums.ID, r.Checksums.Digest))))
}

func rdVersion(v string) bool {
	return releaseversion.Valid(v) && strings.Contains(v, "-rd.")
}

func (i *rdInstallation) supportedArch() bool {
	return i != nil && (i.arch == "amd64" || i.arch == "arm64")
}

func rdArchiveName(v, arch string) string {
	return "sub2api_" + v + "_linux_" + arch + ".tar.gz"
}

// Numeric IDs come from the repository API, never from the browser.
func rdAssetURL(id int64) string {
	return fmt.Sprintf("https://api.github.com/repos/%s/releases/assets/%d", RDReleaseRepo, id)
}

func (s *UpdateService) rdCandidate(r *GitHubRelease) (rdRelease, bool) {
	if !s.rd.supportedArch() || r == nil || r.Draft || r.Prerelease || !strings.HasPrefix(r.TagName, rdTagPrefix) {
		return rdRelease{}, false
	}
	v := strings.TrimPrefix(r.TagName, rdTagPrefix)
	if !rdVersion(v) {
		return rdRelease{}, false
	}
	item := rdRelease{Version: v, Info: ReleaseInfo{Name: r.Name, Body: r.Body, PublishedAt: r.PublishedAt, HTMLURL: "https://github.com/" + RDReleaseRepo + "/releases/tag/" + r.TagName}}
	for _, a := range r.Assets {
		switch a.Name {
		case rdArchiveName(v, s.rd.arch):
			if item.Archive.ID != 0 || !validRDAsset(a, maxDownloadSize) {
				return rdRelease{}, false
			}
			item.Archive = a
		case "checksums.txt":
			if item.Checksums.ID != 0 || !validRDAsset(a, 1<<20) {
				return rdRelease{}, false
			}
			item.Checksums = a
		}
	}
	return item, item.Archive.ID > 0 && item.Checksums.ID > 0 && item.Archive.ID != item.Checksums.ID
}

var rdDigest = regexp.MustCompile("^sha256:[0-9a-f]{64}$")

func validRDAsset(a GitHubAsset, limit int64) bool {
	return a.ID > 0 && a.State == "uploaded" && a.Size > 0 && a.Size <= limit && rdDigest.MatchString(a.Digest)
}

func (s *UpdateService) rdCandidates(ctx context.Context, older bool) ([]rdRelease, error) {
	releases, err := s.githubClient.FetchRecentReleases(ctx, RDReleaseRepo, 100)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	out := make([]rdRelease, 0)
	for _, r := range releases {
		item, ok := s.rdCandidate(r)
		if !ok || seen[item.Version] || (older && releaseversion.Compare(item.Version, s.currentVersion) >= 0) {
			continue
		}
		seen[item.Version] = true
		out = append(out, item)
	}
	sort.Slice(out, func(i, j int) bool { return releaseversion.Compare(out[i].Version, out[j].Version) > 0 })
	if older && len(out) > maxRollbackVersions {
		out = out[:maxRollbackVersions]
	}
	return out, nil
}

func (s *UpdateService) rdRollbackList(ctx context.Context) ([]RollbackVersion, error) {
	choices, err := s.rdCandidates(ctx, true)
	if err != nil {
		return nil, err
	}
	list := make([]RollbackVersion, 0, len(choices))
	for _, r := range choices {
		list = append(list, RollbackVersion{Version: r.Version, Fingerprint: r.fingerprint(), PublishedAt: r.Info.PublishedAt, HTMLURL: r.Info.HTMLURL})
	}
	return list, nil
}

type rdCacheEntry struct {
	Release   rdRelease
	Timestamp int64
}

func (s *UpdateService) latestRD(ctx context.Context, force bool) (rdRelease, bool, error) {
	if !force && s.cache != nil {
		var entry rdCacheEntry
		raw, err := s.cache.GetUpdateInfo(ctx)
		if err == nil && json.Unmarshal([]byte(raw), &entry) == nil && time.Now().Unix()-entry.Timestamp < updateCacheTTL &&
			rdVersion(entry.Release.Version) && entry.Release.Archive.Name == rdArchiveName(entry.Release.Version, s.rd.arch) {
			return entry.Release, true, nil
		}
	}
	choices, err := s.rdCandidates(ctx, false)
	if err != nil || len(choices) == 0 {
		if err == nil && s.cache != nil {
			// A withdrawn release must not reappear on the next unforced check.
			_ = s.cache.SetUpdateInfo(ctx, "{}", time.Second)
		}
		return rdRelease{}, false, err
	}
	if s.cache != nil {
		data, _ := json.Marshal(rdCacheEntry{Release: choices[0], Timestamp: time.Now().Unix()})
		_ = s.cache.SetUpdateInfo(ctx, string(data), updateCacheTTL*time.Second)
	}
	return choices[0], false, nil
}

func (s *UpdateService) rdInfo(ctx context.Context, r rdRelease) *UpdateInfo {
	info := &UpdateInfo{CurrentVersion: s.currentVersion, BuildType: s.buildType, ReleaseChannel: "rd", LatestVersion: r.Version, TargetVersion: r.Version}
	if r.Version != "" {
		info.ReleaseInfo = &r.Info
		info.ReleaseFingerprint = r.fingerprint()
		info.HasUpdate = releaseversion.Compare(r.Version, s.currentVersion) > 0
	}
	if s.CheckInstallSupport() != nil {
		info.BlockedReason = "当前环境仅支持检查更新，在线安装需要启用平滑重载的 Linux 二开正式版"
		return info
	}
	if st, err := os.Lstat(s.rd.path + ".backup"); err == nil && st.Mode().IsRegular() {
		meta, err := os.Lstat(s.rd.path + ".backup.sha256")
		info.BackupAvailable = err == nil && meta.Mode().IsRegular() && meta.Size() == 64
	}
	pending, err := s.rd.pending(ctx)
	if err != nil {
		info.BlockedReason = "无法核对已安装程序，请检查安装目录"
		return info
	}
	if pending != "" {
		info.HasUpdate = false
		info.PendingVersion = pending
		info.BlockedReason = "请先重启服务以应用已安装版本"
	}
	return info
}

func (s *UpdateService) checkRD(ctx context.Context, force bool) (*UpdateInfo, error) {
	// Keep the initial local state available even if GitHub hangs. The browser
	// has a 30s deadline, and the staged binary and issue checks have their own budgets.
	metadataCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	r, cached, err := s.latestRD(metadataCtx, force)
	info := s.rdInfo(ctx, r)
	info.Cached = cached
	info.ReleaseReview, info.ReviewUnavailable = s.releaseReview(ctx, force)
	if err != nil {
		info.Warning = "无法读取二开版本，请检查网络和仓库读取权限"
	} else if r.Version == "" {
		info.NoRelease = true
	}
	return info, nil
}

func (s *UpdateService) installRDUpdate(ctx context.Context) error {
	r, _, err := s.latestRD(ctx, true)
	if err != nil {
		return fmt.Errorf("无法读取二开发布版本")
	}
	info := s.rdInfo(ctx, r)
	if info.BlockedReason != "" {
		return ErrUpdateBlocked
	}
	if !info.HasUpdate {
		return ErrNoUpdateAvailable
	}
	expected, ok := ctx.Value(updateExpectation{}).(updateExpectation)
	if !ok || expected.version != r.Version || expected.fingerprint != r.fingerprint() {
		return infraerrors.Conflict("UPDATE_CHANGED", "安装包已变化，请重新检查后再更新")
	}
	return s.applyRD(ctx, r)
}

// The worker keeps serving from its original inode until the administrator requests a reload.
// Inspect the canonical entrypoint, since /proc/self/exe can now point at the backup.
func (i *rdInstallation) pending(ctx context.Context) (string, error) {
	st, err := os.Lstat(i.path)
	if err != nil {
		return "", err
	}
	if os.SameFile(st, i.running) {
		return "", nil
	}
	v, _, err := rdBinaryVersion(ctx, i.path)
	return v, err
}

var rdVersionOutput = regexp.MustCompile(`Sub2API ([0-9.]+-rd\.[0-9]+) \(commit: ([^,]+), built:`)

func rdBinaryVersion(ctx context.Context, path string) (string, string, error) {
	st, err := os.Lstat(path)
	if err != nil || !st.Mode().IsRegular() {
		return "", "", fmt.Errorf("无效的程序文件")
	}
	if err := sysutil.VerifyBinaryForCurrentPlatform(path); err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "-version")
	cmd.Env = sysutil.CleanSupervisorEnv(os.Environ())
	data, err := cmd.CombinedOutput()
	parts := rdVersionOutput.FindSubmatch(data)
	if err != nil || len(parts) != 3 || !rdVersion(string(parts[1])) {
		return "", "", fmt.Errorf("二开程序版本校验失败")
	}
	return string(parts[1]), string(parts[2]), nil
}

func (s *UpdateService) applyRD(ctx context.Context, r rdRelease) error {
	if err := s.CheckInstallSupport(); err != nil {
		return err
	}
	i := s.rd
	if pending, err := i.pending(ctx); err != nil || pending != "" {
		return ErrUpdateBlocked
	}
	tmp, err := os.MkdirTemp(filepath.Dir(i.path), ".rd-update-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(tmp); err != nil {
			slog.Warn("清理更新临时目录失败", "error", err)
		}
	}()
	checks, err := s.githubClient.FetchChecksumFile(ctx, rdAssetURL(r.Checksums.ID))
	if err != nil || int64(len(checks)) != r.Checksums.Size || fmt.Sprintf("sha256:%x", sha256.Sum256(checks)) != r.Checksums.Digest {
		return fmt.Errorf("校验文件下载或验证失败")
	}
	commit, err := rdChecksumRecord(checks, r.Archive)
	if err != nil {
		return err
	}
	archive := filepath.Join(tmp, r.Archive.Name)
	if err := s.githubClient.DownloadFile(ctx, rdAssetURL(r.Archive.ID), archive, r.Archive.Size); err != nil {
		return fmt.Errorf("二开程序包下载失败")
	}
	if st, err := os.Stat(archive); err != nil || st.Size() != r.Archive.Size {
		return fmt.Errorf("二开程序包长度不符")
	}
	if err := verifyChecksumData(archive, checks); err != nil {
		return err
	}
	binary := filepath.Join(tmp, filepath.Base(i.path))
	if err := s.extractBinary(archive, binary); err != nil {
		return err
	}
	if err := os.Chmod(binary, i.running.Mode().Perm()); err != nil {
		return err
	}
	v, sha, err := rdBinaryVersion(ctx, binary)
	if err != nil || v != r.Version || sha != commit {
		return fmt.Errorf("程序版本或提交与发布记录不符")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// Hard-link the verified running file first. The entrypoint is never absent, even on a crash.
	old := filepath.Join(tmp, "old")
	if err := os.Link(i.path, old); err != nil {
		return fmt.Errorf("备份失败: %w", err)
	}
	if st, err := os.Stat(old); err != nil || !os.SameFile(st, i.running) {
		return ErrUpdateBlocked
	}
	hash, err := binaryDigest(old)
	if err != nil {
		return err
	}
	meta := filepath.Join(tmp, "backup.sha256")
	if err := os.WriteFile(meta, []byte(hash), 0600); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(old, i.path+".backup"); err != nil {
		return err
	}
	if err := os.Rename(meta, i.path+".backup.sha256"); err != nil {
		return err
	}
	return os.Rename(binary, i.path)
}

func binaryDigest(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, readErr := io.Copy(h, f)
	closeErr := f.Close()
	if readErr != nil {
		return "", readErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

var rdCommit = regexp.MustCompile("^[0-9a-f]{40}$")

func rdChecksumRecord(data []byte, asset GitHubAsset) (string, error) {
	var commit string
	matches := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "# commit ") {
			if commit != "" {
				return "", fmt.Errorf("重复的发布提交记录")
			}
			commit = strings.TrimSpace(strings.TrimPrefix(line, "# commit "))
		}
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == asset.Name {
			if "sha256:"+fields[0] != asset.Digest {
				return "", fmt.Errorf("发布文件摘要不一致")
			}
			matches++
		}
	}
	if matches != 1 || !rdCommit.MatchString(commit) {
		return "", fmt.Errorf("缺少发布文件校验记录")
	}
	return commit, nil
}

var ErrRollbackChanged = infraerrors.Conflict("ROLLBACK_CHANGED", "回退目标或安装状态已变化，请重新检查更新")

// BackupExpectation distinguishes a verified history item from undoing a staged install.
// Empty expectations are reserved for older clients that restore with an empty POST.
type BackupExpectation struct {
	BackupVersion string `json:"backup_version"`
	Fingerprint   string `json:"fingerprint"`
	UndoVersion   string `json:"undo_version"`
}

type LocalBackup struct {
	Version     string `json:"version"`
	BackedUpAt  string `json:"backed_up_at"`
	Fingerprint string `json:"fingerprint"`
	Newer       bool   `json:"newer,omitempty"`
}

// LocalRollbackVersion is requested only when opening history, independently of GitHub.
// A staged install uses the separate undo action, never a history row.
func (s *UpdateService) LocalRollbackVersion(ctx context.Context) (*LocalBackup, error) {
	if err := s.CheckInstallSupport(); err != nil {
		return nil, err
	}
	if st, err := os.Lstat(s.rd.path); err != nil || !os.SameFile(st, s.rd.running) {
		return nil, ErrRollbackChanged
	}
	backup, err := s.verifiedRDBackup(ctx)
	if err != nil || backup == nil || backup.Version == s.currentVersion {
		return nil, err
	}
	return backup, nil
}

func (s *UpdateService) verifiedRDBackup(ctx context.Context) (*LocalBackup, error) {
	backup := s.rd.path + ".backup"
	meta := backup + ".sha256"
	st, fileErr := os.Lstat(backup)
	check, metaErr := os.Lstat(meta)
	if os.IsNotExist(fileErr) && os.IsNotExist(metaErr) {
		return nil, nil
	}
	if fileErr != nil || metaErr != nil || !st.Mode().IsRegular() || !check.Mode().IsRegular() || check.Size() != 64 {
		return nil, fmt.Errorf("找不到完整的程序备份")
	}
	expected, err := os.ReadFile(meta)
	if err != nil {
		return nil, fmt.Errorf("无法读取程序备份摘要")
	}
	hash, err := binaryDigest(backup)
	if err != nil || hash != string(expected) {
		return nil, fmt.Errorf("程序备份校验失败")
	}
	if current, err := os.Lstat(backup); err != nil || !os.SameFile(st, current) {
		return nil, ErrRollbackChanged
	}
	version, _, err := rdBinaryVersion(ctx, backup)
	if err != nil {
		return nil, fmt.Errorf("无法核对备份程序版本")
	}
	// The hard link retains the original binary mtime. The digest is created at backup time.
	return &LocalBackup{
		Version: version, Fingerprint: hash, BackedUpAt: check.ModTime().UTC().Format(time.RFC3339),
		Newer: releaseversion.Compare(version, s.currentVersion) > 0,
	}, nil
}

func (s *UpdateService) restoreRDBackup(ctx context.Context, expected BackupExpectation) error {
	backup, err := s.verifiedRDBackup(ctx)
	if err != nil {
		return err
	}
	if backup == nil {
		return fmt.Errorf("找不到完整的程序备份")
	}
	i := s.rd
	if expected.UndoVersion != "" {
		pending, err := i.pending(ctx)
		st, statErr := os.Lstat(i.path + ".backup")
		if err != nil || pending != expected.UndoVersion || statErr != nil || !os.SameFile(st, i.running) {
			return ErrRollbackChanged
		}
	} else if expected.BackupVersion != "" || expected.Fingerprint != "" {
		st, err := os.Lstat(i.path)
		if err != nil || !os.SameFile(st, i.running) || backup.Version != expected.BackupVersion ||
			backup.Fingerprint != expected.Fingerprint || backup.Version == s.currentVersion {
			return ErrRollbackChanged
		}
	}
	if err := os.Rename(i.path+".backup", i.path); err != nil {
		return err
	}
	_ = os.Remove(i.path + ".backup.sha256")
	return nil
}

// CurrentVersion reports the serving worker, independent of GitHub and the on-disk binary.
func (s *UpdateService) CurrentVersion() string { return s.currentVersion }

func (s *UpdateService) RestoredVersion(ctx context.Context) (string, bool, error) {
	if err := s.CheckInstallSupport(); err != nil {
		return "", false, err
	}
	version, err := s.rd.pending(ctx)
	return version, version != "", err
}
