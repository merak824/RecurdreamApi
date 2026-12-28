package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/releaseversion"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type rdReviewIssue struct {
	Number      int64           `json:"number"`
	State       string          `json:"state"`
	Title       string          `json:"title"`
	Body        string          `json:"body"`
	PullRequest json.RawMessage `json:"pull_request,omitempty"`
	User        struct {
		Login string `json:"login"`
		Type  string `json:"type"`
	} `json:"user"`
}

var rdReviewMarker = regexp.MustCompile(`^<!-- rd-release-review:v1 [a-f0-9]{64} -->`)
var rdReviewTitle = regexp.MustCompile(`^\[RD 发布暂停\] 上游 v([0-9.]+) 需要人工审核$`)

// Only expose typed fields from our release workflow. Never forward Issue markdown.
func (i *rdReviewIssue) review() *service.ReleaseReview {
	if i.Number <= 0 || i.State != "open" || len(i.PullRequest) != 0 ||
		i.User.Login != "github-actions[bot]" || i.User.Type != "Bot" || !rdReviewMarker.MatchString(i.Body) {
		return nil
	}
	title := rdReviewTitle.FindStringSubmatch(i.Title)
	if len(title) != 2 || !releaseversion.Valid(title[1]) {
		return nil
	}
	return &service.ReleaseReview{
		Issue: i.Number, Version: title[1],
		Conflicts: strings.Contains(i.Body, "\n### 待人工合并的文件"),
		Database:  strings.Contains(i.Body, "\n### 数据库兼容性待审核"),
	}
}

func (c *githubReleaseClient) FetchReleaseReview(ctx context.Context) (*service.ReleaseReview, error) {
	const endpoint = "https://api.github.com/repos/" + service.RDReleaseRepo +
		"/issues?state=open&creator=github-actions%5Bbot%5D&per_page=100"
	req, err := c.newAPIRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub Issues returned %d", resp.StatusCode)
	}
	var issues []rdReviewIssue
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&issues); err != nil {
		return nil, err
	}
	if issues == nil {
		return nil, fmt.Errorf("GitHub Issues returned a null list")
	}
	for idx := range issues {
		if review := issues[idx].review(); review != nil {
			return review, nil
		}
	}
	return nil, nil
}
