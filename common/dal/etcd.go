package dal

import (
	. "go-cron-job/master/config"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type EtcdHelper struct {
	cli     *clientv3.Client
	kv      clientv3.KV
	lease   clientv3.Lease
	watcher clientv3.Watcher
}

func NewEtcdHelper() (*EtcdHelper, error) {
	cfg := clientv3.Config{
		Endpoints:   Cfg.Etcd.Endpoints,
		DialTimeout: Cfg.Etcd.DialTimeout,
		Username:    Cfg.Etcd.Username,
		Password:    Cfg.Etcd.Password,
	}
	cli, err := clientv3.New(cfg)
	if err != nil {
		return nil, err
	}
	return &EtcdHelper{
		cli:     cli,
		kv:      clientv3.NewKV(cli),
		lease:   clientv3.NewLease(cli),
		watcher: clientv3.NewWatcher(cli),
	}, nil
}

func (eh *EtcdHelper) Close() {
	eh.cli.Close()
}

func (eh *EtcdHelper) Client() *clientv3.Client {
	return eh.cli
}

func (eh *EtcdHelper) KV() clientv3.KV {
	return eh.kv
}

func (eh *EtcdHelper) Lease() clientv3.Lease {
	return eh.lease
}

func (eh *EtcdHelper) Watcher() clientv3.Watcher {
	return eh.watcher
}
