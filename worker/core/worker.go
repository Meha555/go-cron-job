package core

import (
	"context"
	"go-cron-job/common/model"
	. "go-cron-job/worker/config"
	"go-cron-job/worker/manager"

	"github.com/Meha555/go-tinylog"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type Worker struct {
	scher *JobScheduler
	// exitCh chan struct{}
}

func NewJobService() *Worker {
	return &Worker{
		scher: NewJobScheduler(),
	}
}

func (w *Worker) Start() {
	// TODO 同步工作
	go w.watcherJob()
	go w.watcherKill()
}

// watcher 监听协程，监听Job目录的变化
func (w *Worker) watcherJob() {
	// 1. 先获取一下dir目录下的所有任务，获取其revision作为监听的起始点
	foundJobs, revision, err := manager.JobMgr.FetchAll(context.Background(), Cfg.Etcd.JobDir)
	if err != nil {
		logger.Errorf("watcher fetchall job in %s failed, err: %v", Cfg.Etcd.JobDir, err)
		return
	}
	if len(foundJobs) > 0 {
		for _, foundJob := range foundJobs {
			// 初始化全量任务
			logger.Infof("ADD Job: %s", foundJob.Name)
			w.scher.PostEvent(&JobEvent{kJobEventAdd, foundJob})
		}
	}

	// 2. 从该revision处，向后监听目录变化
	startRevision := revision + 1
	onPut := func(watchEv *clientv3.Event) {
		if job, err := model.ParseJob(watchEv.Kv.Value); err == nil {
			logger.Infof("ADD Job: %s", job.Name)
			w.scher.PostEvent(&JobEvent{kJobEventAdd, job})
		}
	}
	onDelete := func(watchEv *clientv3.Event) {
		jobName := model.ExtractJobName(watchEv.Kv.Key, Cfg.Etcd.JobDir)
		logger.Infof("REMOVE Job: %s", jobName)
		w.scher.PostEvent(&JobEvent{kJobEventRemove, &model.Job{Name: jobName}})
	}
	manager.JobMgr.Watch(context.Background(), Cfg.Etcd.JobDir, onPut, onDelete, clientv3.WithRev(startRevision))
}

// watcher 监听协程，监听Kill目录的
func (w *Worker) watcherKill() {
	onPut := func(watchEv *clientv3.Event) {
		jobName := model.ExtractJobName(watchEv.Kv.Key, Cfg.Etcd.KillDir)
		logger.Infof("KILL Job: %s", jobName)
		w.scher.PostEvent(&JobEvent{kJobEventKill, &model.Job{Name: jobName}})
	}
	manager.JobMgr.Watch(context.Background(), Cfg.Etcd.KillDir, onPut, nil)
}

var (
	logger *tinylog.Logger
)

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "core", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}
