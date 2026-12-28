//go:build unit

package service

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type updateServiceCacheStub struct {
	data string
}

func (s *updateServiceCacheStub) GetUpdateInfo(context.Context) (string, error) {
	if s.data == "" {
		return "", errors.New("cache miss")
	}
	return s.data, nil
}

func (s *updateServiceCacheStub) SetUpdateInfo(_ context.Context, data string, _ time.Duration) error {
	s.data = data
	return nil
}

type updateServiceGitHubClientStub struct {
	release        *GitHubRelease
	recentReleases []*GitHubRelease
	recentErr      error
}

func (s *updateServiceGitHubClientStub) FetchLatestRelease(context.Context, string) (*GitHubRelease, error) {
	return s.release, nil
}

func (s *updateServiceGitHubClientStub) FetchRecentReleases(context.Context, string, int) ([]*GitHubRelease, error) {
	return s.recentReleases, s.recentErr
}

func (s *updateServiceGitHubClientStub) DownloadFile(context.Context, string, string, int64) error {
	panic("DownloadFile should not be called when no update is available")
}

func (s *updateServiceGitHubClientStub) FetchChecksumFile(context.Context, string) ([]byte, error) {
	panic("FetchChecksumFile should not be called when no update is available")
}

func TestUpdateServicePerformUpdateNoUpdateReturnsSentinel(t *testing.T) {
	svc, _ := rdTestSetup(t)
	require.ErrorIs(t, svc.PerformUpdate(context.Background()), ErrNoUpdateAvailable)
}

func TestUpdateServiceReadOnlyBuilds(t *testing.T) {
	for _, mode := range []string{"container", "source", "plain", "unsupported", "other_arch"} {
		t.Run(mode, func(t *testing.T) {
			svc, c := rdTestSetup(t)
			want := ErrUpdateBlocked
			switch mode {
			case "container":
				containerizedRuntimeDetector = func() bool { return true }
				want = ErrContainerUpdateUnsupported
			case "source":
				svc.buildType = "source"
			case "plain":
				svc.currentVersion = "0.2.32"
			case "other_arch":
				svc.rd.arch = "386"
			case "unsupported":
				svc.rd.path = ""
			}
			ctx := context.Background()
			c.recentReleases = []*GitHubRelease{{TagName: "v9.9.9"}, rdTestRelease("0.2.33-rd.1", 1)}
			if mode == "other_arch" {
				c.recentReleases[1].Assets[0].Name = rdArchiveName("0.2.33-rd.1", "386")
			}
			info, err := svc.CheckUpdate(ctx, true)
			require.NoError(t, err)
			require.Equal(t, RDReleaseRepo, c.repo)
			if mode == "other_arch" {
				require.Empty(t, info.LatestVersion)
			} else {
				require.Equal(t, "0.2.33-rd.1", info.LatestVersion)
			}
			require.NotEmpty(t, info.BlockedReason)
			require.ErrorIs(t, svc.PerformUpdate(WithUpdateExpectation(ctx, info.TargetVersion, info.ReleaseFingerprint)), want)
			require.ErrorIs(t, svc.Rollback(ctx, BackupExpectation{}), want)
			require.ErrorIs(t, svc.RollbackToVersion(ctx, "0.2.30-rd.1"), want)
			_, err = svc.LocalRollbackVersion(ctx)
			require.ErrorIs(t, err, want)
			_, err = svc.ListRollbackVersions(ctx)
			require.ErrorIs(t, err, want)
		})
	}
}

func TestUpdateServiceExtractBinarySupportsWindowsZip(t *testing.T) {
	archivePath := filepath.Join(t.TempDir(), "sub2api_0.2.5_windows_amd64.zip")
	destPath := filepath.Join(t.TempDir(), "sub2api")

	archiveFile, err := os.Create(archivePath)
	require.NoError(t, err)
	zipWriter := zip.NewWriter(archiveFile)
	entry, err := zipWriter.Create("release/sub2api.exe")
	require.NoError(t, err)
	_, err = io.WriteString(entry, "windows-binary")
	require.NoError(t, err)
	require.NoError(t, zipWriter.Close())
	require.NoError(t, archiveFile.Close())

	svc := &UpdateService{}
	require.NoError(t, svc.extractBinary(archivePath, destPath))

	contents, err := os.ReadFile(destPath)
	require.NoError(t, err)
	require.Equal(t, "windows-binary", string(contents))
}
