package manager

import (
	"context"
	"go-cron-job/common/dal"
	"go-cron-job/common/model"

	"go.etcd.io/etcd/api/v3/mvccpb"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type JobManager struct {
	etcdHelper *dal.EtcdHelper
}

func (jm *JobManager) FetchAll(ctx context.Context, jobNamePrefix string) (foundJobs []*model.Job, revision int64, err error) {
	logger.Debugf("FetchAll job with prefix: %s", jobNamePrefix)
	var resp *clientv3.GetResponse
	resp, err = jm.etcdHelper.KV().Get(ctx, jobNamePrefix, clientv3.WithPrefix())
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
	watchEvCh := jm.etcdHelper.Watcher().Watch(ctx, jobNamePrefix, opts...)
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

func (jm *JobManager) Helper() *dal.EtcdHelper {
	return jm.etcdHelper
}

func newJobManager() *JobManager {
	etcdHelper, err := dal.NewEtcdHelper()
	if err != nil {
		panic(err)
	}
	return &JobManager{
		etcdHelper: etcdHelper,
	}
}

var (
	JobMgr *JobManager
)

func init() {
	JobMgr = newJobManager()
}
