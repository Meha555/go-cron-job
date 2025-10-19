package v1

import (
	"go-cron-job/master/server/api"
	"go-cron-job/master/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type WorkerController struct{}

func (wc *WorkerController) RegisterRouter(router *gin.RouterGroup) {
	group := router.Group("/workers")
	group.GET("", wc.ListWorkers)
}

// @Summary		列出所有worker节点
// @Description	列出所有worker节点
// @Tags			worker
// @Produce		json
// @Success		200	{object}	api.Response{data=[]model.Worker}
// @Failure		500	{object}	api.Response{data=string}
// @Router			/workers [get]
func (wc *WorkerController) ListWorkers(c *gin.Context) {
	wokers, err := service.WorkerSrv.Discover(c)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrnoDiscoverWorkerFailed, err.Error())
	}
	api.RespSuccess(c, wokers)
}
