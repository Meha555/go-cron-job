package core

import (
	"context"
	"go-cron-job/common/dal"
	"go-cron-job/common/model"
	. "go-cron-job/worker/config"
	"path"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type Registerer struct {
	etcdHelper *dal.EtcdHelper
}

func newRegisterer() *Registerer {
	etcdHelper, err := dal.NewEtcdHelper()
	if err != nil {
		panic(err)
	}
	return &Registerer{
		etcdHelper: etcdHelper,
	}
}

func (r *Registerer) Register(ctx context.Context, worker *model.Worker) (err error) {
	logger.Infof("register worker: %+v", worker)
	var leaseResp *clientv3.LeaseGrantResponse
	leaseResp, err = r.etcdHelper.Lease().Grant(ctx, 10)
	if err != nil {
		return
	}

	keepAliveCtx, keepAliveCancelFunc := context.WithCancel(ctx)
	keepAliveCh, err := r.etcdHelper.Lease().KeepAlive(keepAliveCtx, leaseResp.ID)
	if err != nil {
		goto FAIL
	}
	go func() {
		defer keepAliveCancelFunc() // 调用这个是为了防止ctx泄露。
		for resp := range keepAliveCh {
			if resp == nil {
				return
			}
		}
	}()

	_, err = r.etcdHelper.KV().Put(ctx, path.Join(Cfg.Etcd.WorkerDir, worker.IP), worker.Status, clientv3.WithLease(leaseResp.ID))
	if err != nil {
		goto FAIL
	}
	return

FAIL:
	keepAliveCancelFunc()
	r.etcdHelper.Lease().Revoke(ctx, leaseResp.ID)
	return
}

var Regist *Registerer

func init() {
	Regist = newRegisterer()
}
