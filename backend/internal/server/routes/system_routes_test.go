//go:build unit

package routes

import (
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestSystemRoutes(t *testing.T) {
	router := gin.New()
	registerSystemRoutes(router.Group("/admin"), &handler.Handlers{
		Admin: &handler.AdminHandlers{System: &admin.SystemHandler{}},
	})
	var got []string
	for _, route := range router.Routes() {
		got = append(got, route.Method+" "+route.Path)
	}
	require.ElementsMatch(t, []string{
		"GET /admin/system/version",
		"GET /admin/system/check-updates",
		"GET /admin/system/rollback-versions",
		"POST /admin/system/update",
		"POST /admin/system/restart",
		"POST /admin/system/rollback",
	}, got)
}
