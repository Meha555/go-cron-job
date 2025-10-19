package service

import (
	"context"
	"go-cron-job/common/dal"
	"go-cron-job/common/model"
	. "go-cron-job/master/config"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type WorkerService struct {
	etcdHelper *dal.EtcdHelper
}

func (wc *WorkerService) Discover(ctx context.Context) (workers []*model.Worker, err error) {
	var resp *clientv3.GetResponse
	resp, err = wc.etcdHelper.KV().Get(ctx, Cfg.Etcd.WorkerDir, clientv3.WithPrefix())
	if err != nil {
		return
	}
	if resp.Count > 0 {
		for _, kv := range resp.Kvs {
			workerIP := model.ExtractWorkerIP(kv.Key, Cfg.Etcd.WorkerDir)
			workers = append(workers, &model.Worker{
				IP:     workerIP,
				Status: model.WorkerStatus(kv.Value),
			})
		}
	}
	return
}

func newWorkerService() *WorkerService {
	etcdHelper, err := dal.NewEtcdHelper()
	if err != nil {
		panic(err)
	}
	return &WorkerService{
		etcdHelper: etcdHelper,
	}
}
