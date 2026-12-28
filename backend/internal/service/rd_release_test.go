//go:build unit

package service

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const rdTestCommit = "1234567890123456789012345678901234567890"

type rdTestClient struct {
	updateServiceGitHubClientStub
	files map[string][]byte
	repo  string
}

func (c *rdTestClient) FetchRecentReleases(ctx context.Context, repo string, limit int) ([]*GitHubRelease, error) {
	c.repo = repo
	return c.updateServiceGitHubClientStub.FetchRecentReleases(ctx, repo, limit)
}
func (c *rdTestClient) DownloadFile(_ context.Context, url, dest string, max int64) error {
	data, ok := c.files[url]
	if !ok || int64(len(data)) > max {
		return errors.New("invalid asset request")
	}
	return os.WriteFile(dest, data, 0600)
}
func (c *rdTestClient) FetchChecksumFile(_ context.Context, url string) ([]byte, error) {
	return c.files[url], nil
}

func rdTestAsset(name string, id int64, data []byte) GitHubAsset {
	return GitHubAsset{Name: name, State: "uploaded", ID: id, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data))}
}
func rdTestRelease(v string, id int64) *GitHubRelease {
	return &GitHubRelease{TagName: rdTagPrefix + v, Body: "release " + v, Assets: []GitHubAsset{
		rdTestAsset(rdArchiveName(v, "amd64"), id, []byte("archive")),
		rdTestAsset("checksums.txt", id+1, []byte("checks")),
	}}
}

func rdTestSetup(t *testing.T) (*UpdateService, *rdTestClient) {
	t.Helper()
	prev := containerizedRuntimeDetector
	containerizedRuntimeDetector = func() bool { return false }
	t.Cleanup(func() { containerizedRuntimeDetector = prev })
	c := &rdTestClient{files: make(map[string][]byte)}
	svc := NewUpdateService(&updateServiceCacheStub{}, c, "0.2.32-rd.2", "release")
	require.NotNil(t, svc.rd)
	path := filepath.Join(t.TempDir(), "sub2api.exe")
	require.NoError(t, os.WriteFile(path, []byte("running"), 0755))
	st, err := os.Stat(path)
	require.NoError(t, err)
	svc.rd = &rdInstallation{arch: "amd64", path: path, running: st}
	return svc, c
}

type rdReviewTestClient struct {
	*rdTestClient
	review *ReleaseReview
	err    error
	calls  int
}

func (c *rdReviewTestClient) FetchReleaseReview(context.Context) (*ReleaseReview, error) {
	c.calls++
	return c.review, c.err
}

func TestRDReviewSeparateFromInstallableVersions(t *testing.T) {
	svc, client := rdTestSetup(t)
	c := &rdReviewTestClient{rdTestClient: client, review: &ReleaseReview{
		Issue: 1, Version: "0.2.33", Conflicts: true, Database: true,
	}}
	svc.githubClient = c
	check := func(force bool) *UpdateInfo {
		info, err := svc.CheckUpdate(context.Background(), force)
		require.NoError(t, err)
		return info
	}
	info := check(false)
	require.Equal(t, c.review, info.ReleaseReview)
	require.Empty(t, info.Warning)
	require.True(t, info.NoRelease)
	require.False(t, info.HasUpdate)
	require.Empty(t, info.TargetVersion)
	require.Empty(t, info.ReleaseFingerprint)
	require.NotNil(t, check(false).ReleaseReview)
	require.Equal(t, 1, c.calls)
	c.recentReleases = []*GitHubRelease{rdTestRelease("0.2.32-rd.3", 1)}
	info = check(true)
	require.NotNil(t, info.ReleaseReview)
	require.True(t, info.HasUpdate)
	require.Equal(t, "0.2.32-rd.3", info.TargetVersion)
	c.err = errors.New("issues unavailable")
	info = check(true)
	require.True(t, info.ReviewUnavailable)
	require.NotNil(t, info.ReleaseReview)
	require.NotEmpty(t, info.ReleaseFingerprint)
	require.Empty(t, info.Warning)
	c.err, c.review = nil, nil
	require.True(t, check(false).ReviewUnavailable)
	require.Equal(t, 3, c.calls)
	info = check(true)
	require.Nil(t, info.ReleaseReview)
	require.False(t, info.ReviewUnavailable)
	c.recentErr = errors.New("release list unavailable")
	c.review = &ReleaseReview{Issue: 2, Version: "0.2.34", Database: true}
	info = check(true)
	require.Equal(t, c.review, info.ReleaseReview)
	require.False(t, info.ReviewUnavailable)
	require.False(t, info.NoRelease)
	require.NotEmpty(t, info.Warning)
}

func TestRDReadyReleasesOnly(t *testing.T) {
	svc, c := rdTestSetup(t)
	ctx := context.Background()
	c.recentReleases = []*GitHubRelease{{TagName: "v1.2.3"}, nil, rdTestRelease("0.2.32-rd.10", 4), rdTestRelease("0.2.32-rd.3", 6)}
	for n, alter := range []func(*GitHubRelease){
		func(r *GitHubRelease) { r.Draft = true }, func(r *GitHubRelease) { r.Prerelease = true },
		func(r *GitHubRelease) { r.Assets = r.Assets[:1] },
		func(r *GitHubRelease) { r.Assets[0].Name = rdArchiveName("0.2.33-rd.1", "arm64") },
		func(r *GitHubRelease) { r.Assets[0].State = "starter" },
		func(r *GitHubRelease) { r.Assets[1].Digest = "" },
		func(r *GitHubRelease) { r.Assets = append(r.Assets, r.Assets[0]) },
		func(r *GitHubRelease) { r.TagName = "v0.2.33-rd.1" },
		func(r *GitHubRelease) { r.TagName = "rd/v0.2.33" },
	} {
		bad := rdTestRelease("0.2.33-rd.1", int64(20+n*2))
		alter(bad)
		c.recentReleases = append(c.recentReleases, bad)
	}
	info, err := svc.CheckUpdate(ctx, true)
	require.NoError(t, err)
	require.Equal(t, "merak824/RecurdreamApi", c.repo)
	require.Equal(t, "rd", info.ReleaseChannel)
	require.Equal(t, "0.2.32-rd.10", info.LatestVersion)
	require.True(t, info.HasUpdate)
	require.NotEmpty(t, info.ReleaseFingerprint)
	for index, v := range []string{"0.2.31-rd.2", "0.2.32-rd.1", "0.2.31-rd.9", "0.2.30-rd.1"} {
		c.recentReleases = append(c.recentReleases, rdTestRelease(v, int64(50+index*2)))
	}
	history, err := svc.ListRollbackVersions(ctx)
	require.NoError(t, err)
	require.Len(t, history, 3)
	require.Equal(t, "0.2.32-rd.1", history[0].Version)
	require.Equal(t, "0.2.31-rd.9", history[1].Version)
	require.ErrorIs(t, svc.RollbackToVersion(ctx, "0.2.30-rd.1"), ErrRollbackVersionNotAllowed)
	require.ErrorIs(t, svc.RollbackToVersion(ctx, info.LatestVersion), ErrRollbackVersionNotAllowed)
	c.recentReleases = nil
	info, _ = svc.CheckUpdate(ctx, true)
	require.Empty(t, info.LatestVersion)
	info, _ = svc.CheckUpdate(ctx, false)
	require.Empty(t, info.LatestVersion)
	c.recentErr = errors.New("offline")
	info, _ = svc.CheckUpdate(ctx, true)
	require.NotEmpty(t, info.Warning)
	require.Empty(t, info.LatestVersion)
	require.False(t, info.HasUpdate)
}

// Build real, tiny executables in an isolated directory. No running server files are touched.
func rdTestProgram(t *testing.T, v string) []byte {
	t.Helper()
	dir := t.TempDir()
	source := fmt.Sprintf("package main\nfunc main(){println(%q)}\n", "Sub2API "+v+" (commit: "+rdTestCommit+", built: test)")
	require.NoError(t, os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0600))
	cmd := exec.Command("go", "build", "-o", "test.exe", "main.go")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	program, err := os.ReadFile(filepath.Join(dir, "test.exe"))
	require.NoError(t, err)
	return program
}

func (c *rdTestClient) add(t *testing.T, v string, program []byte, id int64, commit string) *GitHubRelease {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	require.NoError(t, tw.WriteHeader(&tar.Header{Name: "sub2api", Mode: 0755, Size: int64(len(program))}))
	_, err := tw.Write(program)
	require.NoError(t, err)
	require.NoError(t, tw.Close())
	require.NoError(t, gz.Close())
	archive := rdArchiveName(v, "amd64")
	checks := []byte(fmt.Sprintf("# commit %s\n%x  %s\n", commit, sha256.Sum256(buf.Bytes()), archive))
	c.files[rdAssetURL(id)] = buf.Bytes()
	c.files[rdAssetURL(id+1)] = checks
	r := rdTestRelease(v, id)
	r.Assets = []GitHubAsset{rdTestAsset(archive, id, buf.Bytes()), rdTestAsset("checksums.txt", id+1, checks)}
	c.recentReleases = append(c.recentReleases, r)
	return r
}

func TestRDAtomicInstallUndoRestartAndRollback(t *testing.T) {
	svc, c := rdTestSetup(t)
	ctx := context.Background()
	old, v := svc.currentVersion, "0.2.33-rd.1"
	original, next := rdTestProgram(t, old), rdTestProgram(t, v)
	path := svc.rd.path
	require.NoError(t, os.WriteFile(path, original, 0755))
	c.add(t, old, original, 1, rdTestCommit)
	r := c.add(t, v, next, 3, rdTestCommit)
	info, _ := svc.CheckUpdate(ctx, true)
	approved := WithUpdateExpectation(ctx, v, info.ReleaseFingerprint)
	err := svc.PerformUpdate(ctx)
	require.Error(t, err)
	r.Assets[0].ID = 90
	err = svc.PerformUpdate(approved)
	require.Error(t, err)
	r.Assets[0].ID = 3
	for _, id := range []int64{3, 4} {
		payload := c.files[rdAssetURL(id)]
		payload[0] ^= 1
		err = svc.PerformUpdate(approved)
		require.Error(t, err)
		payload[0] ^= 1
		require.NoFileExists(t, path+".backup")
		st, err := os.Stat(path)
		require.NoError(t, err)
		require.True(t, os.SameFile(st, svc.rd.running))
	}
	other := c.add(t, "0.2.33-rd.2", next, 5, strings.Repeat("b", 40))
	candidate, _ := svc.rdCandidate(other)
	require.ErrorContains(t, svc.applyRD(ctx, candidate), "版本或提交")
	c.recentReleases = c.recentReleases[:2]
	for attempt := 0; attempt < 2; attempt++ {
		err := svc.PerformUpdate(approved)
		require.NoError(t, err)
		info, _ = svc.CheckUpdate(ctx, false)
		require.Equal(t, v, info.PendingVersion)
		require.Equal(t, old, svc.CurrentVersion())
		require.True(t, info.BackupAvailable)
		require.True(t, info.Cached)
		require.False(t, info.HasUpdate)
		err = svc.PerformUpdate(approved)
		require.Error(t, err)
		if attempt == 0 {
			require.NoError(t, svc.Rollback())
			pending, required, err := svc.RestoredVersion(ctx)
			require.NoError(t, err)
			require.Empty(t, pending)
			require.False(t, required)
		}
	}
	// Model a successful worker handoff by pinning the new inode as the running one.
	svc.rd.running, err = os.Stat(path)
	require.NoError(t, err)
	svc.currentVersion = v
	info, _ = svc.CheckUpdate(ctx, false)
	require.Empty(t, info.PendingVersion)
	require.False(t, info.HasUpdate)
	require.NoError(t, svc.RollbackToVersion(ctx, old))
	info, _ = svc.CheckUpdate(ctx, true)
	require.Equal(t, old, info.PendingVersion)
	require.NoError(t, svc.Rollback())
	require.NoError(t, svc.RollbackToVersion(ctx, old))
	require.NoError(t, os.WriteFile(path+".backup.sha256", []byte(strings.Repeat("0", 64)), 0600))
	require.ErrorContains(t, svc.Rollback(), "校验失败")
	require.FileExists(t, path)
}
