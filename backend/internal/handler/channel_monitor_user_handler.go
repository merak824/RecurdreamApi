package handler

import (
	"context"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/domain"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/handler/dto"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// ChannelMonitorUserHandler 渠道监控用户只读 handler。
type ChannelMonitorUserHandler struct {
	v2             *service.ChannelMonitorV2Service
	groups         service.GroupRepository
	monitorService *service.ChannelMonitorService
	settingService *service.SettingService
}

// NewChannelMonitorUserHandler 创建 handler。
// settingService 用于每次请求前读取功能开关；关闭时 List/GetStatus 直接返回空/404。
func NewChannelMonitorUserHandler(
	monitorService *service.ChannelMonitorService,
	settingService *service.SettingService,
	v2 *service.ChannelMonitorV2Service,
	groups service.GroupRepository,
) *ChannelMonitorUserHandler {
	return &ChannelMonitorUserHandler{
		v2:             v2,
		groups:         groups,
		monitorService: monitorService,
		settingService: settingService,
	}
}

// featureEnabled 返回当前渠道监控功能是否开启。
// settingService 为 nil（测试场景）视为启用。
func (h *ChannelMonitorUserHandler) featureEnabled(c *gin.Context) bool {
	if h.settingService == nil {
		return true
	}
	runtime := h.settingService.GetChannelMonitorRuntime(c.Request.Context())
	return runtime.Enabled && runtime.Mode == service.ChannelMonitorModeV1
}

// quotaVisible 返回用户端是否展示配额/余额快照（channel_monitor_show_quota，
// fail-closed：未配置/非 "true" 一律视为关闭）。settingService 为 nil 时 fail-closed。
func (h *ChannelMonitorUserHandler) quotaVisible(c *gin.Context) bool {
	if h.settingService == nil {
		return false
	}
	return h.settingService.GetChannelMonitorRuntime(c.Request.Context()).ShowQuota
}

// --- Response ---

type channelMonitorUserListItem struct {
	Stale                bool                                 `json:"stale,omitempty"`
	HasAvailability7d    bool                                 `json:"has_availability_7d"`
	GroupID              *int64                               `json:"group_id,omitempty"`
	ID                   int64                                `json:"id"`
	Name                 string                               `json:"name"`
	Provider             string                               `json:"provider"`
	GroupName            string                               `json:"group_name"`
	PrimaryModel         string                               `json:"primary_model"`
	PrimaryStatus        string                               `json:"primary_status"`
	PrimaryLatencyMs     *int                                 `json:"primary_latency_ms"`
	PrimaryPingLatencyMs *int                                 `json:"primary_ping_latency_ms"`
	Availability7d       float64                              `json:"availability_7d"`
	ExtraModels          []dto.ChannelMonitorExtraModelStatus `json:"extra_models"`
	Timeline             []channelMonitorUserTimelinePoint    `json:"timeline"`
	// LatestQuota 主模型最近配额快照；channel_monitor_show_quota=false 时
	// 由 userMonitorViewToItem 的调用方传入 false 剥离（服务端脱敏，非仅前端隐藏）。
	LatestQuota *domain.MonitorQuotaSnapshot `json:"latest_quota,omitempty"`
}

// channelMonitorPublicListItem is the intentionally reduced status-page view.
// Keep internal identifiers, group names, endpoints, keys and error details out
// of the unauthenticated response.
type channelMonitorPublicListItem struct {
	Stale                bool                              `json:"stale,omitempty"`
	HasAvailability7d    bool                              `json:"has_availability_7d"`
	Range                string                            `json:"range,omitempty"`
	SuccessRate          *float64                          `json:"success_rate,omitempty"`
	TTFTP50Ms            *int64                            `json:"ttft_p50_ms,omitempty"`
	Name                 string                            `json:"name"`
	Provider             string                            `json:"provider"`
	PrimaryModel         string                            `json:"primary_model"`
	PrimaryStatus        string                            `json:"primary_status"`
	PrimaryLatencyMs     *int                              `json:"primary_latency_ms"`
	PrimaryPingLatencyMs *int                              `json:"primary_ping_latency_ms"`
	Availability7d       float64                           `json:"availability_7d"`
	Timeline             []channelMonitorUserTimelinePoint `json:"timeline"`
}

// channelMonitorUserTimelinePoint 主模型最近一次检测的 timeline 点。
// 仅用于用户视图 list 响应，admin 视图不使用。
type channelMonitorUserTimelinePoint struct {
	Status        string `json:"status"`
	LatencyMs     *int   `json:"latency_ms"`
	PingLatencyMs *int   `json:"ping_latency_ms"`
	CheckedAt     string `json:"checked_at"`
}

type channelMonitorUserDetailResponse struct {
	ID        int64                         `json:"id"`
	Name      string                        `json:"name"`
	Provider  string                        `json:"provider"`
	GroupName string                        `json:"group_name"`
	Models    []channelMonitorUserModelStat `json:"models"`
}

type channelMonitorUserModelStat struct {
	Model           string   `json:"model"`
	LatestStatus    string   `json:"latest_status"`
	LatestLatencyMs *int     `json:"latest_latency_ms"`
	Availability7d  *float64 `json:"availability_7d"`
	Availability15d *float64 `json:"availability_15d"`
	Availability30d *float64 `json:"availability_30d"`
	AvgLatency7dMs  *int     `json:"avg_latency_7d_ms"`
}

func userMonitorViewToItem(v *service.UserMonitorView, includeQuota bool) channelMonitorUserListItem {
	extras := make([]dto.ChannelMonitorExtraModelStatus, 0, len(v.ExtraModels))
	for _, e := range v.ExtraModels {
		extras = append(extras, dto.ChannelMonitorExtraModelStatus{
			Model:     e.Model,
			Status:    e.Status,
			LatencyMs: e.LatencyMs,
		})
	}
	item := channelMonitorUserListItem{
		GroupID:              v.GroupID,
		Stale:                v.Stale,
		HasAvailability7d:    v.HasAvailability7d,
		ID:                   v.ID,
		Name:                 v.Name,
		Provider:             v.Provider,
		GroupName:            v.GroupName,
		PrimaryModel:         v.PrimaryModel,
		PrimaryStatus:        v.PrimaryStatus,
		PrimaryLatencyMs:     v.PrimaryLatencyMs,
		PrimaryPingLatencyMs: v.PrimaryPingLatencyMs,
		Availability7d:       v.Availability7d,
		ExtraModels:          extras,
		Timeline:             userMonitorTimelineToResponse(v.Timeline),
	}
	if includeQuota {
		item.LatestQuota = v.LatestQuota
	}
	return item
}

func userMonitorViewToPublicItem(v *service.UserMonitorView) channelMonitorPublicListItem {
	return channelMonitorPublicListItem{
		Stale:                v.Stale,
		HasAvailability7d:    v.HasAvailability7d,
		Name:                 v.Name,
		Provider:             v.Provider,
		PrimaryModel:         v.PrimaryModel,
		PrimaryStatus:        v.PrimaryStatus,
		PrimaryLatencyMs:     v.PrimaryLatencyMs,
		PrimaryPingLatencyMs: v.PrimaryPingLatencyMs,
		Availability7d:       v.Availability7d,
		Timeline:             userMonitorTimelineToResponse(v.Timeline),
	}
}

func userMonitorTimelineToResponse(points []service.UserMonitorTimelinePoint) []channelMonitorUserTimelinePoint {
	timeline := make([]channelMonitorUserTimelinePoint, 0, len(points))
	for _, p := range points {
		timeline = append(timeline, channelMonitorUserTimelinePoint{
			Status:        p.Status,
			LatencyMs:     p.LatencyMs,
			PingLatencyMs: p.PingLatencyMs,
			CheckedAt:     p.CheckedAt.UTC().Format(time.RFC3339),
		})
	}
	return timeline
}

func userMonitorDetailToResponse(d *service.UserMonitorDetail) *channelMonitorUserDetailResponse {
	models := make([]channelMonitorUserModelStat, 0, len(d.Models))
	for _, m := range d.Models {
		models = append(models, channelMonitorUserModelStat{
			Model:           m.Model,
			LatestStatus:    m.LatestStatus,
			LatestLatencyMs: m.LatestLatencyMs,
			Availability7d:  m.Availability7d,
			Availability15d: m.Availability15d,
			Availability30d: m.Availability30d,
			AvgLatency7dMs:  m.AvgLatency7dMs,
		})
	}
	return &channelMonitorUserDetailResponse{
		ID:        d.ID,
		Name:      d.Name,
		Provider:  d.Provider,
		GroupName: d.GroupName,
		Models:    models,
	}
}

// --- Handlers ---

// List GET /api/v1/channel-monitors
func (h *ChannelMonitorUserHandler) List(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.Success(c, gin.H{"items": []channelMonitorUserListItem{}})
		return
	}
	views, err := h.monitorService.ListUserView(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	includeQuota := h.quotaVisible(c)
	items := make([]channelMonitorUserListItem, 0, len(views))
	for _, v := range views {
		items = append(items, userMonitorViewToItem(v, includeQuota))
	}
	response.Success(c, gin.H{"items": items})
}

// ListPublic GET /api/v1/public/channel-monitors
// Returns the same live health source as the authenticated page with a smaller,
// cacheable payload suitable for the public homepage.
func (h *ChannelMonitorUserHandler) ListPublic(c *gin.Context) {
	c.Header("Cache-Control", "public, max-age=10, stale-while-revalidate=50")
	ctx := c.Request.Context()
	if h.settingService != nil {
		rt := h.settingService.GetChannelMonitorRuntime(ctx)
		if rt.PassiveAggregationAllowed() {
			items, err := h.publicPlatforms(ctx)
			if err != nil && !errors.Is(err, service.ErrChannelMonitorDisabled) {
				response.ErrorFrom(c, err)
				return
			}
			response.Success(c, gin.H{"items": items})
			return
		}
		if !rt.ActiveProbesAllowed() {
			response.Success(c, gin.H{"items": []channelMonitorPublicListItem{}})
			return
		}
	}
	views, err := h.monitorService.ListUserView(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	items := make([]channelMonitorPublicListItem, 0, len(views))
	for _, v := range views {
		items = append(items, userMonitorViewToPublicItem(v))
	}
	response.Success(c, gin.H{"items": items})
}

// Public traffic is always scoped before aggregation, even for an empty allowlist.
func (h *ChannelMonitorUserHandler) publicPlatforms(ctx context.Context) ([]channelMonitorPublicListItem, error) {
	items := []channelMonitorPublicListItem{}
	filter, err := h.v2.ParseFilter("90m", nil, nil, nil)
	if err != nil {
		return items, err
	}
	groups, err := h.groups.ListActive(ctx)
	if err != nil {
		return items, err
	}
	filter.RestrictGroups = true
	for _, g := range groups {
		if g.Status == service.StatusActive && !g.IsExclusive && g.SubscriptionType == service.SubscriptionTypeStandard {
			filter.AllowedGroupIDs = append(filter.AllowedGroupIDs, g.ID)
		}
	}
	if len(filter.AllowedGroupIDs) == 0 {
		return items, nil
	}
	matrix, err := h.v2.Matrix(ctx, filter, service.ChannelMonitorV2GroupByPlatform, false)
	if err != nil || matrix == nil {
		return items, err
	}
	return publicPlatformItems(matrix), nil
}

func publicPlatformItems(matrix *service.ChannelMonitorV2Matrix) []channelMonitorPublicListItem {
	items := make([]channelMonitorPublicListItem, 0, len(matrix.Items))
	stale := matrix.Coverage.Stale
	statuses := map[string]string{"healthy": "operational", "warning": "degraded", "critical": "failed"}
	for _, row := range matrix.Items {
		if !row.Metrics.HasRequests {
			continue
		}
		item := channelMonitorPublicListItem{
			Name:     row.Platform,
			Provider: row.Platform,
			Range:    "90m",
			Stale:    stale,
			Timeline: []channelMonitorUserTimelinePoint{},
		}
		if !stale {
			item.PrimaryStatus = statuses[row.Health.Overall]
			item.SuccessRate = &row.Metrics.SuccessRate
			item.TTFTP50Ms = row.Metrics.TTFT.P50Ms
		}
		items = append(items, item)
	}
	return items
}

// GetStatus GET /api/v1/channel-monitors/:id/status
func (h *ChannelMonitorUserHandler) GetStatus(c *gin.Context) {
	if !h.featureEnabled(c) {
		response.ErrorFrom(c, service.ErrChannelMonitorNotFound)
		return
	}
	// 复用 admin.ParseChannelMonitorID 保持错误码与日志一致。
	id, ok := admin.ParseChannelMonitorID(c)
	if !ok {
		return
	}
	detail, err := h.monitorService.GetUserDetail(c.Request.Context(), id)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, userMonitorDetailToResponse(detail))
}
