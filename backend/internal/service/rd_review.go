package service

import (
	"context"
	"sync"
	"time"
)

// ReleaseReview is advisory and never supplies an installation target or URL.
type ReleaseReview struct {
	Issue     int64  `json:"issue"`
	Version   string `json:"version"`
	Conflicts bool   `json:"conflicts"`
	Database  bool   `json:"database"`
}

type releaseReviewReader interface {
	FetchReleaseReview(ctx context.Context) (*ReleaseReview, error)
}

type releaseReviewCache struct {
	mu          sync.Mutex
	until       time.Time
	review      *ReleaseReview
	unavailable bool
}

func (s *UpdateService) releaseReview(ctx context.Context, force bool) (*ReleaseReview, bool) {
	reader, ok := s.githubClient.(releaseReviewReader)
	if !ok {
		return nil, true
	}
	cache := &s.review
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if !force && time.Now().Before(cache.until) {
		return cache.review, cache.unavailable
	}
	// Do not let a missing Issues permission or a slow API disable a verified release.
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	review, err := reader.FetchReleaseReview(ctx)
	if err != nil {
		cache.unavailable = true
		cache.until = time.Now().Add(time.Minute)
	} else {
		cache.review, cache.unavailable = review, false
		cache.until = time.Now().Add(10 * time.Minute)
	}
	return cache.review, cache.unavailable
}
