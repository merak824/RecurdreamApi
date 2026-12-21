package handler

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestUserMonitorViewToPublicItemRedactsInternalFields(t *testing.T) {
	latency := 1200
	ping := 90
	groupID := int64(88)
	view := &service.UserMonitorView{
		GroupID:              &groupID,
		HasAvailability7d:    true,
		ID:                   42,
		Name:                 "GPT PLUS",
		Provider:             "openai",
		GroupName:            "internal-vip-group",
		PrimaryModel:         "gpt-5.6-sol",
		PrimaryStatus:        "operational",
		PrimaryLatencyMs:     &latency,
		PrimaryPingLatencyMs: &ping,
		Availability7d:       99.5,
		ExtraModels: []service.ExtraModelStatus{
			{Model: "internal-fallback-model", Status: "operational"},
		},
		Timeline: []service.UserMonitorTimelinePoint{
			{
				Status:        "operational",
				LatencyMs:     &latency,
				PingLatencyMs: &ping,
				CheckedAt:     time.Date(2026, 7, 27, 0, 0, 0, 0, time.UTC),
			},
		},
	}

	payload, err := json.Marshal(userMonitorViewToPublicItem(view))
	require.NoError(t, err)
	require.JSONEq(t, `{
		"name":"GPT PLUS",
		"provider":"openai",
		"primary_model":"gpt-5.6-sol",
		"primary_status":"operational",
		"primary_latency_ms":1200,
		"primary_ping_latency_ms":90,
		"availability_7d":99.5,
		"has_availability_7d":true,
		"timeline":[{
			"status":"operational",
			"latency_ms":1200,
			"ping_latency_ms":90,
			"checked_at":"2026-07-27T00:00:00Z"
		}]
	}`, string(payload))
	require.NotContains(t, string(payload), "42")
	require.NotContains(t, string(payload), "internal-vip-group")
	require.NotContains(t, string(payload), "internal-fallback-model")
}

type publicMonitorGroups struct {
	service.GroupRepository
	groups []service.Group
}

func (g publicMonitorGroups) ListActive(context.Context) ([]service.Group, error) {
	return g.groups, nil
}

type publicMonitorRepo struct {
	service.ChannelMonitorV2Repository
	filter  service.ChannelMonitorV2Filter
	groupBy service.ChannelMonitorV2GroupBy
	admin   bool
}

func (r *publicMonitorRepo) GetConfig(context.Context) (*service.ChannelMonitorV2Config, error) {
	return &service.ChannelMonitorV2Config{Enabled: true, RefreshIntervalSeconds: 300}, nil
}
func (r *publicMonitorRepo) GetMatrix(_ context.Context, filter service.ChannelMonitorV2Filter, _ service.ChannelMonitorV2Config, by service.ChannelMonitorV2GroupBy, admin bool) (*service.ChannelMonitorV2Matrix, error) {
	r.filter, r.groupBy, r.admin = filter, by, admin
	return &service.ChannelMonitorV2Matrix{
		Coverage: service.ChannelMonitorV2Coverage{DataThrough: time.Now()},
		Items: []service.ChannelMonitorV2MatrixRow{
			{Platform: "openai", GroupName: "private-name", Model: "private-model", Health: service.ChannelMonitorV2Health{Overall: "warning"}, Metrics: service.ChannelMonitorV2Metric{HasRequests: true, RequestCount: 100, SuccessRate: 0.8, ErrorRate: 0.15}},
			{Platform: "no-traffic"},
		},
	}, nil
}
func TestChannelMonitorPublicV2ScopeAndProjection(t *testing.T) {
	repo := &publicMonitorRepo{}
	groups := publicMonitorGroups{groups: []service.Group{
		{ID: 1, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard, IsExclusive: true},
		{ID: 2, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeSubscription},
		{ID: 3, Status: "disabled", SubscriptionType: service.SubscriptionTypeStandard},
	}}
	h := NewChannelMonitorUserHandler(nil, nil, service.NewChannelMonitorV2Service(repo), &groups)
	items, err := h.publicPlatforms(context.Background())
	require.NoError(t, err)
	require.Empty(t, items)
	require.Empty(t, repo.groupBy, "empty allowlist must not query the matrix")
	groups.groups = append(groups.groups, service.Group{ID: 4, Status: service.StatusActive, SubscriptionType: service.SubscriptionTypeStandard})
	items, err = h.publicPlatforms(context.Background())
	require.NoError(t, err)
	require.True(t, repo.filter.RestrictGroups)
	require.Equal(t, []int64{4}, repo.filter.AllowedGroupIDs)
	require.Equal(t, "90m", repo.filter.Range)
	require.Equal(t, service.ChannelMonitorV2GroupByPlatform, repo.groupBy)
	require.False(t, repo.admin)
	require.Len(t, items, 1)
	require.Equal(t, "degraded", items[0].PrimaryStatus)
	require.Equal(t, 0.8, *items[0].SuccessRate)
	raw, err := json.Marshal(items)
	require.NoError(t, err)
	for _, key := range []string{"private-", "group_id", "request_count", "latest_quota", "no-traffic"} {
		require.NotContains(t, string(raw), key)
	}
}
