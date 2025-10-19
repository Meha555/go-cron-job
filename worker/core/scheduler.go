package core

import (
	"context"
	"errors"
	"go-cron-job/common/model"
	. "go-cron-job/worker/config"
	"go-cron-job/worker/utils/lock"
	"time"

	"github.com/hashicorp/cronexpr"
)

type JobSchedulePlan struct {
	Job      *model.Job
	Expr     *cronexpr.Expression // 解析过后的表达式
	NextTime time.Time            // 下次调度时间
}

func NewJobSchedulePlan(job *model.Job) (plan *JobSchedulePlan, err error) {
	var expr *cronexpr.Expression
	expr, err = cronexpr.Parse(job.CronExpr)
	if err != nil {
		return
	}
	return &JobSchedulePlan{
		Job:      job,
		Expr:     expr,
		NextTime: expr.Next(time.Now()),
	}, nil
}

// JobExecuteContext 表示任务执行的状态（上下文）
type JobExecuteContext struct {
	Job        *model.Job
	PlanTime   time.Time          // 理论调度时间
	RealTime   time.Time          // 实际调度时间
	CancelCtx  context.Context    // Job.Command的取消ctx
	CancelFunc context.CancelFunc // Job.Command的取消函数
}

func NewJobExecuteContext(plan *JobSchedulePlan) (ctx *JobExecuteContext, err error) {
	ctx = &JobExecuteContext{
		Job:      plan.Job,
		PlanTime: plan.NextTime,
		RealTime: time.Now(),
	}
	ctx.CancelCtx, ctx.CancelFunc = context.WithCancel(context.Background())
	return
}

type JobScheduler struct {
	jobEventsCh  chan *JobEvent                // ETCD任务事件队列
	jobPlanTable map[string]*JobSchedulePlan   // 任务调度计划表
	JobExecTable map[string]*JobExecuteContext // 正在执行的任务表
	jobResultCh  chan *JobExecuteResult        // 任务执行结果队列
	exer         *JobExecutor
	collector    *JobCollector
}

func NewJobScheduler() *JobScheduler {
	s := &JobScheduler{
		jobEventsCh:  make(chan *JobEvent, Cfg.JobEvChCap),
		jobPlanTable: make(map[string]*JobSchedulePlan),
		JobExecTable: make(map[string]*JobExecuteContext),
		jobResultCh:  make(chan *JobExecuteResult, Cfg.JobResChCap),
		collector:    NewCollector(Cfg.MongoDb.URI, Cfg.MongoDb.ConnectTimeout),
	}
	if s.collector == nil {
		return nil
	}
	s.exer = NewJobExecutor(s)
	go s.doSchedule()
	return s
}

func (js *JobScheduler) doSchedule() {
	// 初始化timer（初始时任务表为空，所以这里肯定是写死的1s）
	scheduleTimer := time.NewTimer(js.tryScheduleAndExec())
	defer scheduleTimer.Stop()

	for {
		select {
		case jobEv := <-js.jobEventsCh:
			js.handleJobEvent(jobEv)
		case jobRes := <-js.jobResultCh:
			js.handleJobResult(jobRes)
		case <-scheduleTimer.C:
		}
		// 这行调度任务并重置定时器之所以不放在case <-scheduleTimer.C:中，是因为handleJobEvent中会添加和删除任务，即改动了jobPlanTable。为了尽快让改动对实际调度的任务产生影响，需要在handleJobEvent后也执行这句
		scheduleTimer.Reset(js.tryScheduleAndExec())
	}
}

func (js *JobScheduler) handleJobEvent(jobEv *JobEvent) {
	// 维护内存中的Job列表，和ETCD保持一致
	switch jobEv.EventType {
	case kJobEventAdd:
		if plan, err := NewJobSchedulePlan(jobEv.Job); err != nil {
			logger.Errorf("parse job(%s)'s schedule plan failed: %v", jobEv.Job.Name, err)
		} else {
			js.jobPlanTable[jobEv.Job.Name] = plan
		}
	case kJobEventRemove:
		if _, exists := js.jobPlanTable[jobEv.Job.Name]; exists {
			delete(js.jobPlanTable, jobEv.Job.Name)
		}
	case kJobEventKill:
		if jobExecCtx, executing := js.JobExecTable[jobEv.Job.Name]; executing {
			jobExecCtx.CancelFunc()
		}
	default:
		logger.Errorf("unknown job event type: %v", jobEv.EventType)
	}
}

func (js *JobScheduler) handleJobResult(jobRes *JobExecuteResult) {
	// 删除执行完的任务记录
	delete(js.JobExecTable, jobRes.ExecCtx.Job.Name)

	// 生成执行日志
	if !errors.Is(jobRes.Err, lock.ErrLockBusy) {
		jobLog := &model.JobLog{
			Name:      jobRes.ExecCtx.Job.Name,
			Command:   jobRes.ExecCtx.Job.Command,
			Output:    string(jobRes.Output),
			PlanTime:  jobRes.ExecCtx.PlanTime.UnixMilli(),
			RealTime:  jobRes.ExecCtx.RealTime.UnixMilli(),
			StartTime: jobRes.StartTime.UnixMilli(),
			EndTime:   jobRes.EndTime.UnixMilli(),
		}
		if jobRes.Err != nil {
			jobLog.Err = jobRes.Err.Error()
		}
		js.collector.SendLog(jobLog)
	}

}

// tryScheduleAndExec 尝试调度并通知执行任务，返回最近一个的即将过期的任务的时间戳
func (js *JobScheduler) tryScheduleAndExec() time.Duration {
	var nearestTime *time.Time // 最近一个的即将过期的任务的时间戳
	// 0. 计算当前时间
	now := time.Now()
	// 1. 遍历所有任务，找出可能要执行的任务（过期的任务）
	for _, plan := range js.jobPlanTable {
		if !plan.NextTime.After(now) {
			// 通知执行任务
			js.tryExec(plan)
			// 更新下次调度时间
			plan.NextTime = plan.Expr.Next(now)
		}
		// 3. 统计最近的即将过期的任务的时间戳，用来作为睡眠时间的计算基准
		if nearestTime == nil || plan.NextTime.Before(*nearestTime) {
			nearestTime = &plan.NextTime
		}
	}
	// 4. 返回可以睡眠的时间
	if nearestTime != nil {
		return nearestTime.Sub(now)
	} else {
		// 没有任务时，睡眠1s
		return 1 * time.Second
	}
}

// tryExec 尝试通知执行任务，可能并不通知执行。因为可能该任务上次被通知执行了但还没执行完，那么这次就不再通知执行
func (js *JobScheduler) tryExec(plan *JobSchedulePlan) {
	// 如果任务正在执行，则跳过
	if _, executing := js.JobExecTable[plan.Job.Name]; executing {
		return
	}
	jobExecCtx, err := NewJobExecuteContext(plan)
	if err != nil {
		logger.Errorf("build job execute context failed: %v", err)
		return
	}
	// 保存，标记为正在执行
	js.JobExecTable[plan.Job.Name] = jobExecCtx
	// 通知执行任务
	go js.exer.Execute(jobExecCtx)
}

func (js *JobScheduler) PostEvent(jobEv *JobEvent) {
	js.jobEventsCh <- jobEv
}

func (js *JobScheduler) PostResult(jobRes *JobExecuteResult) {
	js.jobResultCh <- jobRes
}
