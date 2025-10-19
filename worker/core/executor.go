package core

import (
	"go-cron-job/worker/manager"
	"go-cron-job/worker/utils/lock"
	"math/rand"
	"os/exec"
	"time"
)

// JobExecuteResult
type JobExecuteResult struct {
	ExecCtx   *JobExecuteContext
	Err       error
	Output    []byte
	StartTime time.Time
	EndTime   time.Time
}

type JobExecutor struct {
	scher *JobScheduler
}

func NewJobExecutor(scher *JobScheduler) *JobExecutor {
	return &JobExecutor{
		scher: scher,
	}
}

func (je *JobExecutor) Execute(ctx *JobExecuteContext) {
	lock := lock.NewDistributeLock(manager.JobMgr.Helper().KV(), manager.JobMgr.Helper().Lease(), ctx.Job.Name, 5*time.Second)

	var result *JobExecuteResult = &JobExecuteResult{
		ExecCtx: ctx,
	}

	// 上锁前随机睡眠0~1s，避免由于集群内机器时钟不同步或者CPU调度不精准导致的锁倾斜问题
	time.Sleep(time.Duration(rand.Intn(1000)) * time.Millisecond)

	if err := lock.Lock(); err != nil {
		result.Err = err
	} else {
		defer lock.Unlock()
		logger.Debugf("execute job: %+v", ctx.Job)
		cmd := exec.CommandContext(ctx.CancelCtx, "sh", "-c", ctx.Job.Command)
		result.StartTime = time.Now()
		output, err := cmd.CombinedOutput()
		result.Err = err
		result.Output = output
		result.EndTime = time.Now()
	}
	je.scher.PostResult(result)
}
