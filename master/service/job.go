package service

import (
	"context"
	"go-crontab/common/model"
	. "go-crontab/master/config"
	"path"
	"strings"

	"github.com/Meha555/go-tinylog"
	clientv3 "go.etcd.io/etcd/client/v3"
)

type JobManager struct {
	cli   *clientv3.Client
	kv    clientv3.KV
	lease clientv3.Lease
}

func (jm *JobManager) Put(ctx context.Context, job *model.Job) (prevJob *model.Job, err error) {
	if !strings.HasPrefix(job.Name, Cfg.Etcd.JobDir) {
		job.Name = path.Join(Cfg.Etcd.JobDir, job.Name)
	}
	logger.Debugf("Put job: %+v", job)

	var resp *clientv3.PutResponse
	resp, err = jm.kv.Put(ctx, job.Name, job.String(), clientv3.WithPrevKV())
	if err != nil {
		logger.Errorf("Put job %s failed, err: %v", job.Name, err)
		return
	}
	if resp.PrevKv != nil {
		prevJob, err = model.ParseJob(resp.PrevKv.Value)
	}
	return
}

func (jm *JobManager) Get(ctx context.Context, jobName string) (foundJob *model.Job, err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.JobDir, jobName)
	}
	logger.Debugf("Get job name: %s", jobName)
	var resp *clientv3.GetResponse
	resp, err = jm.kv.Get(ctx, jobName)
	if err != nil {
		logger.Errorf("Get job %s failed, err: %v", jobName, err)
		return
	}
	if resp.Count > 0 {
		// job的名字一定唯一
		foundJob, err = model.ParseJob(resp.Kvs[0].Value)
	}
	return
}

func (jm *JobManager) GetMany(ctx context.Context, jobNamePrefix string) (foundJobs []*model.Job, err error) {
	if !strings.HasPrefix(jobNamePrefix, Cfg.Etcd.JobDir) {
		jobNamePrefix = path.Join(Cfg.Etcd.JobDir, jobNamePrefix)
	}
	logger.Debugf("Get job with prefix: %s", jobNamePrefix)
	var resp *clientv3.GetResponse
	resp, err = jm.kv.Get(ctx, jobNamePrefix, clientv3.WithPrefix())
	if err != nil {
		logger.Errorf("Get job with prefix %s failed, err: %v", jobNamePrefix, err)
		return
	}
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

func (jm *JobManager) Delete(ctx context.Context, jobName string) (prevJob *model.Job, err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.JobDir, jobName)
	}
	logger.Debugf("Delete job name: %s", jobName)
	var resp *clientv3.DeleteResponse
	resp, err = jm.kv.Delete(ctx, jobName, clientv3.WithFromKey(), clientv3.WithPrevKV())
	if err != nil {
		logger.Errorf("Delete job %s failed, err: %v", jobName, err)
		return
	}
	if len(resp.PrevKvs) > 0 {
		prevJob, err = model.ParseJob(resp.PrevKvs[0].Value)
	}
	return
}

func (jm *JobManager) DeleteMany(ctx context.Context, jobNamePrefix string) (prevJobs []*model.Job, err error) {
	if !strings.HasPrefix(jobNamePrefix, Cfg.Etcd.JobDir) {
		jobNamePrefix = path.Join(Cfg.Etcd.JobDir, jobNamePrefix)
	}
	logger.Debugf("Delete job with prefix: %s", jobNamePrefix)
	var resp *clientv3.DeleteResponse
	resp, err = jm.kv.Delete(ctx, jobNamePrefix, clientv3.WithPrefix(), clientv3.WithPrevKV())
	if err != nil {
		logger.Errorf("Delete job with prefix %s failed, err: %v", jobNamePrefix, err)
		return
	}
	if len(resp.PrevKvs) > 0 {
		for _, prevKv := range resp.PrevKvs {
			prevJob, e := model.ParseJob(prevKv.Value)
			if e != nil {
				err = e
				return
			}
			prevJobs = append(prevJobs, prevJob)
		}
	}
	return
}

func (jm *JobManager) Kill(ctx context.Context, jobName string) (err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.KillDir, jobName)
	}
	logger.Debugf("Kill job name: %s", jobName)
	// put到etcd，让worker watch监听到这个动作。为了不让这个临时节点占用在etcd中，需要将其删掉，这里采用超时自动过期
	var resp *clientv3.LeaseGrantResponse
	resp, err = jm.lease.Grant(ctx, 2)
	if err != nil {
		return
	}
	_, err = jm.kv.Put(ctx, jobName, "", clientv3.WithLease(resp.ID))
	if err != nil {
		logger.Errorf("Kill job %s failed, err: %v", jobName, err)
		return
	}
	return
}

func (jm *JobManager) Close() error {
	return jm.cli.Close()
}

var (
	JobMgr *JobManager
	logger *tinylog.Logger
)

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "job manager", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}

func Init() {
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
	JobMgr = &JobManager{
		cli:   cli,
		kv:    kv,
		lease: lease,
	}
}
