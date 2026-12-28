package repository

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRDReviewOnlyReadsOpenWorkflowIssue(t *testing.T) {
	issue := rdReviewIssue{
		Number: 1, State: "open", Title: "[RD 发布暂停] 上游 v0.2.33 需要人工审核",
		Body: "<!-- rd-release-review:v1 " + strings.Repeat("a", 64) + " -->\n" +
			"\n### 待人工合并的文件（列出 8 项）\n- private.go\n### 数据库兼容性待审核\n",
	}
	issue.User.Login, issue.User.Type = "github-actions[bot]", "Bot"
	for _, change := range []func(*rdReviewIssue){
		func(i *rdReviewIssue) { i.User.Login = "untrusted" },
		func(i *rdReviewIssue) { i.User.Type = "User" },
		func(i *rdReviewIssue) { i.State = "closed" },
		func(i *rdReviewIssue) { i.PullRequest = json.RawMessage("{}") },
		func(i *rdReviewIssue) { i.Body = "unrelated" },
		func(i *rdReviewIssue) { i.Title = "unrelated" },
		func(i *rdReviewIssue) { i.Title = "[RD 发布暂停] 上游 v0.2.003 需要人工审核" },
		func(i *rdReviewIssue) { i.Number = -1 },
	} {
		fake := issue
		change(&fake)
		require.Nil(t, fake.review())
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/merak824/RecurdreamApi/issues" ||
			r.URL.Query().Get("creator") != "github-actions[bot]" || r.URL.Query().Get("state") != "open" {
			http.Error(w, "unexpected query", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode([]rdReviewIssue{{}, issue})
	}))
	defer srv.Close()
	client := newTestGitHubReleaseClient()
	client.httpClient.Transport = &testTransport{testServerURL: srv.URL}
	result, err := client.FetchReleaseReview(context.Background())
	require.NoError(t, err)
	require.NotNil(t, result)
	require.Equal(t, "0.2.33", result.Version)
	require.EqualValues(t, 1, result.Issue)
	require.True(t, result.Conflicts)
	require.True(t, result.Database)
	out, err := json.Marshal(result)
	require.NoError(t, err)
	require.NotContains(t, string(out), "private.go")
}

func TestRDReviewUnavailableIsNotResolved(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
		failed bool
	}{
		{"limited", http.StatusForbidden, "rate limit exceeded", true},
		{"invalid", http.StatusOK, "truncated", true},
		{"null", http.StatusOK, "null", true},
		{"resolved", http.StatusOK, "[]", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			client := newTestGitHubReleaseClient()
			client.httpClient.Transport = &testTransport{testServerURL: srv.URL}
			result, err := client.FetchReleaseReview(context.Background())
			require.Nil(t, result)
			require.Equal(t, tc.failed, err != nil)
		})
	}
}
