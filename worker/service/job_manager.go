package service

import (
	"context"
	"go-crontab/common/model"
	. "go-crontab/worker/config"

	"go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type JobManager struct {
	cli     *clientv3.Client
	kv      clientv3.KV
	lease   clientv3.Lease
	watcher clientv3.Watcher
}

func (jm *JobManager) FetchAll(ctx context.Context, jobNamePrefix string) (foundJobs []*model.Job, revision int64, err error) {
	logger.Debugf("FetchAll job with prefix: %s", jobNamePrefix)
	var resp *clientv3.GetResponse
	resp, err = jm.kv.Get(ctx, jobNamePrefix, clientv3.WithPrefix())
	if err != nil {
		return
	}
	revision = resp.Header.Revision
	if resp.Count > 0 {
		for _, kv := range resp.Kvs {
			foundJob, e := model.ParseJob(kv.Value)
			if e != nil {
				err = e
				return
			}
			foundJobs = append(foundJobs, foundJob)
		}
	}
	return
}

type WatchHook func(watchEv *clientv3.Event)

func (jm *JobManager) Watch(ctx context.Context, jobNamePrefix string, onPut WatchHook, onDelete WatchHook, opts ...clientv3.OpOption) {
	watchHookNothing := func(*clientv3.Event) {}
	if onPut == nil {
		onPut = watchHookNothing
	}
	if onDelete == nil {
		onDelete = watchHookNothing
	}
	logger.Debugf("Watch jobs with prefix: %s", jobNamePrefix)
	opts = append(opts, clientv3.WithPrefix())
	watchEvCh := jm.watcher.Watch(ctx, jobNamePrefix, opts...)
	for watchResp := range watchEvCh {
		for _, watchEv := range watchResp.Events {
			switch watchEv.Type {
			case mvccpb.PUT:
				onPut(watchEv)
			case mvccpb.DELETE:
				onDelete(watchEv)
			default:
				logger.Errorf("unknown watchEv.Type: %v", watchEv.Type)
				continue
			}
		}
	}
}

func (jm *JobManager) Close() error {
	return jm.cli.Close()
}

var JobMgr *JobManager

func init() {
	cfg := clientv3.Config{
		Endpoints:   Cfg.Etcd.Endpoints,
		DialTimeout: Cfg.Etcd.DialTimeout,
		Username:    Cfg.Etcd.Username,
		Password:    Cfg.Etcd.Password,
	}
	cli, err := clientv3.New(cfg)
	if err != nil {
		panic(err)
	}
	kv := clientv3.NewKV(cli)
	lease := clientv3.NewLease(cli)
	watcher := clientv3.NewWatcher(cli)
	JobMgr = &JobManager{
		cli:     cli,
		kv:      kv,
		lease:   lease,
		watcher: watcher,
	}
}