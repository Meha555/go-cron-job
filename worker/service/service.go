package service

import (
	"context"
	"go-crontab/common/model"
	. "go-crontab/worker/config"

	"github.com/Meha555/go-tinylog"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type JobService struct {
	scher *JobScheduler
	// exitCh chan struct{}
}

func NewJobService() *JobService {
	return &JobService{
		scher: NewJobScheduler(),
	}
}

func (js *JobService) Start() {
	// TODO 同步工作
	go js.watcherJob()
	go js.watcherKill()
}

// watcher 监听协程，监听Job目录的变化
func (js *JobService) watcherJob() {
	// 1. 先获取一下dir目录下的所有任务，获取其revision作为监听的起始点
	foundJobs, revision, err := JobMgr.FetchAll(context.Background(), Cfg.Etcd.JobDir)
	if err != nil {
		logger.Errorf("watcher fetchall job in %s failed, err: %v", Cfg.Etcd.JobDir, err)
		return
	}
	if len(foundJobs) > 0 {
		for _, foundJob := range foundJobs {
			// 初始化全量任务
			logger.Infof("ADD Job: %s", foundJob.Name)
			js.scher.PostEvent(&JobEvent{kJobEventAdd, foundJob})
		}
	}

	// 2. 从该revision处，向后监听目录变化
	startRevision := revision + 1
	onPut := func(watchEv *clientv3.Event) {
		if job, err := model.ParseJob(watchEv.Kv.Value); err == nil {
			logger.Infof("ADD Job: %s", job.Name)
			js.scher.PostEvent(&JobEvent{kJobEventAdd, job})
		}
	}
	onDelete := func(watchEv *clientv3.Event) {
		jobName := model.ExtractJobName(watchEv.Kv.Key, Cfg.Etcd.JobDir)
		logger.Infof("REMOVE Job: %s", jobName)
		js.scher.PostEvent(&JobEvent{kJobEventRemove, &model.Job{Name: jobName}})
	}
	JobMgr.Watch(context.Background(), Cfg.Etcd.JobDir, onPut, onDelete, clientv3.WithRev(startRevision))
}

// watcher 监听协程，监听Kill目录的
func (js *JobService) watcherKill() {
	onPut := func(watchEv *clientv3.Event) {
		jobName := model.ExtractJobName(watchEv.Kv.Key, Cfg.Etcd.KillDir)
		logger.Infof("KILL Job: %s", jobName)
		js.scher.PostEvent(&JobEvent{kJobEventKill, &model.Job{Name: jobName}})
	}
	JobMgr.Watch(context.Background(), Cfg.Etcd.KillDir, onPut, nil)
}

// // scheduler 调度协程，从todoCh中取出过期的job，投递给执行协程
// func (js *JobService) scheduler() {

// }

// // runner 执行协程，执行job并将结果发送到logCh中
// func (js *JobService) runner() {

// }

// // collector 收集协程，从logCh中取出job执行结果，批量提交到数据库
// func (js *JobService) collector() {

// }

var (
	logger *tinylog.Logger
)

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "job manager", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}
