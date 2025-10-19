package v1

import (
	"go-cron-job/master/server/api"
	"time"

	"github.com/gin-gonic/gin"
)

type HealthController struct{}

func (hc *HealthController) RegisterRouter(router *gin.RouterGroup) {
	group := router.Group("/health")
	group.GET("", hc.Health)
}

// @Summary	Health check
// @Produce	json
// @Success	200	{object}	api.Response{data=string}
// @Failure	500	{object}	api.Errno
// @Router		/api/v1/health [get]
func (hc *HealthController) Health(c *gin.Context) {
	api.RespSuccess(c, time.Now().Unix())
}
