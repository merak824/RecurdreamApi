package service

import (
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/stretchr/testify/require"
)

func TestChannelMonitorFreshnessAndAvailability(t *testing.T) {
	now := time.Now()
	m := &ChannelMonitor{IntervalSeconds: 60, JitterSeconds: 10, PrimaryModel: "main", LastCheckedAt: &now}
	latency := 123
	latest := &ChannelMonitorLatest{Model: "main", Status: "operational", CheckedAt: now, LatencyMs: &latency, PingLatencyMs: &latency, Quota: &domain.MonitorQuotaSnapshot{}}
	summary := buildStatusSummary(indexLatestByModel([]*ChannelMonitorLatest{latest}), nil, "main", nil)
	require.False(t, summary.HasAvailability7d)
	require.False(t, summary.Expired(m, now))
	require.False(t, MonitorStatusSummary{}.Expired(m, now))
	deadline := now.Add(203 * time.Second)
	require.False(t, summary.Expired(m, deadline))
	require.True(t, summary.Expired(m, deadline.Add(time.Nanosecond)))
	latest.CheckedAt = now.Add(-time.Hour)
	availability := &ChannelMonitorAvailability{Model: "main", TotalChecks: 3, AvailabilityPct: 0}
	summary = buildStatusSummary(indexLatestByModel([]*ChannelMonitorLatest{latest}), indexAvailabilityByModel([]*ChannelMonitorAvailability{availability}), "main", nil)
	view := buildUserViewFromSummary(m, summary, nil)
	require.True(t, view.Stale)
	require.Empty(t, view.PrimaryStatus)
	require.Nil(t, view.PrimaryLatencyMs)
	require.Nil(t, view.PrimaryPingLatencyMs)
	require.Nil(t, view.LatestQuota)
	require.True(t, view.HasAvailability7d)
	require.Zero(t, view.Availability7d)
	details := mergeModelDetails(m, []*ChannelMonitorLatest{latest}, map[int]map[string]*ChannelMonitorAvailability{7: {"main": availability}})
	require.Empty(t, details[0].LatestStatus)
	require.NotNil(t, details[0].Availability7d)
	require.Nil(t, details[0].Availability15d)
}

func TestChannelMonitorGroupBinding(t *testing.T) {
	m := &ChannelMonitor{Provider: MonitorProviderOpenAI, Endpoint: "https://example.com"}
	id := int64(17)
	label := "Renamed"
	require.NoError(t, applyMonitorUpdate(m, ChannelMonitorUpdateParams{GroupID: &id}))
	require.NoError(t, applyMonitorUpdate(m, ChannelMonitorUpdateParams{GroupName: &label}))
	require.Equal(t, id, *m.GroupID)
	clear := int64(0)
	require.NoError(t, applyMonitorUpdate(m, ChannelMonitorUpdateParams{GroupID: &clear}))
	require.Nil(t, m.GroupID)
	m.GroupID = &id
	provider := MonitorProviderAnthropic
	require.NoError(t, applyMonitorUpdate(m, ChannelMonitorUpdateParams{Provider: &provider}))
	require.Nil(t, m.GroupID)
}

func TestChannelMonitorV2FreshnessUsesConfiguredInterval(t *testing.T) {
	now := time.Now()
	c := ChannelMonitorV2Coverage{DataThrough: now.Add(-12 * time.Minute)}
	require.True(t, c.expired(now, 300))
	require.False(t, c.expired(now, 3600))
	require.False(t, ChannelMonitorV2Coverage{}.expired(now, 300))
	c.RequestedStart = c.DataThrough
	require.False(t, c.expired(now, 300))
	c.ComputedAt = c.DataThrough
	require.True(t, c.expired(now, 300))
}
