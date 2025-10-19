package v1

import (
	"go-cron-job/common/model"
	"go-cron-job/master/server/api"
	"go-cron-job/master/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type JobController struct{}

func (jc *JobController) RegisterRouter(router *gin.RouterGroup) {
	group := router.Group("/jobs")
	group.POST("/", jc.PostJob)
	group.GET("/", jc.GetJob)
	group.GET("/prefix", jc.GetJobs)
	group.DELETE("/", jc.DeleteJob)
	group.DELETE("/prefix", jc.DeleteJobs)
	group.PUT("/kill", jc.KillJob)
}

// @Summary	Create or update a job
// @Produce	json
// @Param		job	body		model.Job	true	"job"
// @Success	200	{object}	model.Job
// @Failure	400	{object}	api.Errno
// @Failure	500	{object}	api.Errno
// @Router		/api/v1/jobs [post]
func (jc *JobController) PostJob(c *gin.Context) {
	var job model.Job
	// TODO 批量提交
	if err := c.ShouldBindJSON(&job); err != nil {
		api.RespFailed(c, http.StatusBadRequest, api.ErrInvalidBody, "bind json failed")
		return
	}

	prevJob, err := service.JobSrv.Put(c.Request.Context(), &job)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "put job failed")
		return
	}
	api.RespSuccess(c, prevJob)
}

// @Summary	Get a job
// @Produce	json
// @Param		name	query		string	true	"job name"
// @Success	200		{object}	model.Job
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/ [get]
func (jc *JobController) GetJob(c *gin.Context) {
	jobName := c.Query("name")
	if jobName == "" {
		api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "job_name is empty")
		return
	}
	prevJob, err := service.JobSrv.Get(c.Request.Context(), jobName)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "get job failed")
		return
	}
	api.RespSuccess(c, prevJob)
}

// @Summary	Get jobs with prefix
// @Produce	json
// @Param		prefix	query		string	true	"job name prefix"
// @Success	200		{object}	[]model.Job
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/prefix [get]
func (jc *JobController) GetJobs(c *gin.Context) {
	jobNamePrefix, exists := c.GetQuery("prefix")
	if !exists {
		api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "job_name_prefix is empty")
		return
	}
	prevJobs, err := service.JobSrv.GetMany(c.Request.Context(), jobNamePrefix)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "get jobs failed")
		return
	}
	api.RespSuccess(c, prevJobs)
}

// @Summary	Delete a job
// @Produce	json
// @Param		name	query		string	true	"job name"
// @Success	200		{object}	model.Job
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/ [delete]
func (jc *JobController) DeleteJob(c *gin.Context) {
	jobName := c.Query("name")
	if jobName == "" {
		api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "job_name is empty")
		return
	}
	prevJob, err := service.JobSrv.Delete(c.Request.Context(), jobName)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "delete job failed")
		return
	}
	api.RespSuccess(c, prevJob)
}

// @Summary	Delete jobs with prefix
// @Produce	json
// @Param		prefix	query		string	true	"job name prefix"
// @Success	200		{object}	[]model.Job
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/prefix/ [delete]
func (jc *JobController) DeleteJobs(c *gin.Context) {
	jobNamePrefix, exists := c.GetQuery("prefix")
	if !exists {
		api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "job_name_prefix is empty")
		return
	}
	prevJobs, err := service.JobSrv.DeleteMany(c.Request.Context(), jobNamePrefix)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "delete jobs failed")
		return
	}
	api.RespSuccess(c, prevJobs)
}

// @Summary	Kill a job
// @Produce	json
// @Param		name	query		string	true	"job name"
// @Success	200		{object}	string
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/kill [get]
func (jc *JobController) KillJob(c *gin.Context) {
	jobName := c.Query("name")
	if jobName == "" {
		api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "job_name is empty")
		return
	}
	err := service.JobSrv.Kill(c.Request.Context(), jobName)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrKillJobFailed)
		return
	}
	api.RespSuccess(c, "killed")
}

// @Summary	Get job logs
// @Produce	json
// @Param		name	query		string	true	"job name"
// @Param		skip	query		int		false	"skip number"
// @Param		limit	query		int		false	"limit number"
// @Success	200		{object}	[]model.JobLog
// @Failure	400		{object}	api.Errno
// @Failure	500		{object}	api.Errno
// @Router		/api/v1/jobs/logs [get]
func (jc *JobController) GetJobLogs(c *gin.Context) {
	var (
		err      error
		jobName  string
		skipNum  int
		limitNum int
	)
	jobName = c.Query("name")
	if skipNumStr, exists := c.GetQuery("skip"); exists {
		skipNum, err = strconv.Atoi(skipNumStr)
		if err != nil {
			api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "skip is invalid")
			return
		}
	}
	if limitNumStr, exists := c.GetQuery("limit"); exists {
		limitNum, err = strconv.Atoi(limitNumStr)
		if err != nil {
			api.RespFailed(c, http.StatusBadRequest, api.ErrParseParam, "limit is invalid")
			return
		}
	}

	jobLogs, err := service.LogSrv.ListJobLogs(c.Request.Context(), jobName, skipNum, limitNum)
	if err != nil {
		api.RespFailed(c, http.StatusInternalServerError, api.ErrInternal, "list job logs failed")
		return
	}
	api.RespSuccess(c, jobLogs)
}
