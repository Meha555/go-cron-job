package lock

import (
	"context"
	"errors"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

var (
	ErrLockBusy    = errors.New("lock is busy to held")
	ErrLockHeld    = errors.New("lock already held")
	ErrLockNotHeld = errors.New("lock not held")
)

type DistributeLock struct {
	key string

	expire   time.Duration
	isLocked bool // 这个可以不加，加了只是可以更快地判断是否加了锁，从而避免执行一些必然失败的代码

	kv                  clientv3.KV
	lease               clientv3.Lease
	leaseID             clientv3.LeaseID
	keepAliveCtx        context.Context
	keepAliveCancelFunc context.CancelFunc
	keepAliveChan       <-chan *clientv3.LeaseKeepAliveResponse
}

func NewDistributeLock(kv clientv3.KV, lease clientv3.Lease, key string, exipre time.Duration) *DistributeLock {
	return &DistributeLock{
		key:      key,
		expire:   exipre,
		kv:       kv,
		lease:    lease,
		isLocked: false,
	}
}

func (dl *DistributeLock) Lock() (err error) {
	if dl.isLocked {
		// 防止递归加锁
		err = ErrLockHeld
		return
	}

	var (
		leaseGrantResp *clientv3.LeaseGrantResponse
		txn            clientv3.Txn
		txnResp        *clientv3.TxnResponse
		ctx            = context.Background()
	)

	// 1. 设置租约
	leaseGrantResp, err = dl.lease.Grant(ctx, int64(dl.expire.Seconds()))
	if err != nil {
		return
	}
	dl.leaseID = leaseGrantResp.ID
	// 2. 自动续约
	dl.keepAliveCtx, dl.keepAliveCancelFunc = context.WithCancel(ctx)
	dl.keepAliveChan, err = dl.lease.KeepAlive(dl.keepAliveCtx, dl.leaseID)
	if err != nil {
		goto FAIL
	}
	// 3. 处理keepalive心跳应答
	go func() {
		for resp := range dl.keepAliveChan {
			if resp == nil {
				return
			}
		}
	}()
	// 4. 提交加锁事务
	txn = dl.kv.Txn(ctx)
	txnResp, err = txn.If(clientv3.Compare(clientv3.CreateRevision(dl.key), "=", 0)).Then(clientv3.OpPut(dl.key, "", clientv3.WithLease(dl.leaseID))).
		Commit()
	if err != nil {
		goto FAIL
	}
	if !txnResp.Succeeded {
		err = ErrLockBusy
		goto FAIL
	}

	// 上锁成功
	dl.isLocked = true
	return

FAIL:
	dl.Unlock()
	return
}

func (dl *DistributeLock) Unlock() (err error) {
	if !dl.isLocked {
		err = ErrLockNotHeld
		return
	}

	dl.keepAliveCancelFunc()                          // 取消自动续租
	dl.lease.Revoke(context.Background(), dl.leaseID) // 立即释放租约
	return
}
