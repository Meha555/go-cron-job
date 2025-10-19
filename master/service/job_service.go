package service

import (
	"context"
	"go-cron-job/common/dal"
	"go-cron-job/common/model"
	. "go-cron-job/master/config"
	"path"
	"strings"

	clientv3 "go.etcd.io/etcd/client/v3"
)

type JobService struct {
	etcdHelper *dal.EtcdHelper
}

func (js *JobService) Put(ctx context.Context, job *model.Job) (prevJob *model.Job, err error) {
	if !strings.HasPrefix(job.Name, Cfg.Etcd.JobDir) {
		job.Name = path.Join(Cfg.Etcd.JobDir, job.Name)
	}
	logger.Debugf("Put job: %+v", job)

	var resp *clientv3.PutResponse
	resp, err = js.etcdHelper.KV().Put(ctx, job.Name, job.String(), clientv3.WithPrevKV())
	if err != nil {
		logger.Errorf("Put job %s failed, err: %v", job.Name, err)
		return
	}
	if resp.PrevKv != nil {
		prevJob, err = model.ParseJob(resp.PrevKv.Value)
	}
	return
}

func (js *JobService) Get(ctx context.Context, jobName string) (foundJob *model.Job, err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.JobDir, jobName)
	}
	logger.Debugf("Get job name: %s", jobName)
	var resp *clientv3.GetResponse
	resp, err = js.etcdHelper.KV().Get(ctx, jobName)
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

func (js *JobService) GetMany(ctx context.Context, jobNamePrefix string) (foundJobs []*model.Job, err error) {
	if !strings.HasPrefix(jobNamePrefix, Cfg.Etcd.JobDir) {
		jobNamePrefix = path.Join(Cfg.Etcd.JobDir, jobNamePrefix)
	}
	logger.Debugf("Get job with prefix: %s", jobNamePrefix)
	var resp *clientv3.GetResponse
	resp, err = js.etcdHelper.KV().Get(ctx, jobNamePrefix, clientv3.WithPrefix())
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

func (js *JobService) Delete(ctx context.Context, jobName string) (prevJob *model.Job, err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.JobDir, jobName)
	}
	logger.Debugf("Delete job name: %s", jobName)
	var resp *clientv3.DeleteResponse
	resp, err = js.etcdHelper.KV().Delete(ctx, jobName, clientv3.WithFromKey(), clientv3.WithPrevKV())
	if err != nil {
		logger.Errorf("Delete job %s failed, err: %v", jobName, err)
		return
	}
	if len(resp.PrevKvs) > 0 {
		prevJob, err = model.ParseJob(resp.PrevKvs[0].Value)
	}
	return
}

func (js *JobService) DeleteMany(ctx context.Context, jobNamePrefix string) (prevJobs []*model.Job, err error) {
	if !strings.HasPrefix(jobNamePrefix, Cfg.Etcd.JobDir) {
		jobNamePrefix = path.Join(Cfg.Etcd.JobDir, jobNamePrefix)
	}
	logger.Debugf("Delete job with prefix: %s", jobNamePrefix)
	var resp *clientv3.DeleteResponse
	resp, err = js.etcdHelper.KV().Delete(ctx, jobNamePrefix, clientv3.WithPrefix(), clientv3.WithPrevKV())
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

func (js *JobService) Kill(ctx context.Context, jobName string) (err error) {
	if !strings.HasPrefix(jobName, Cfg.Etcd.JobDir) {
		jobName = path.Join(Cfg.Etcd.KillDir, jobName)
	}
	logger.Debugf("Kill job name: %s", jobName)
	// put到etcd，让worker watch监听到这个动作。为了不让这个临时节点占用在etcd中，需要将其删掉，这里采用超时自动过期
	var resp *clientv3.LeaseGrantResponse
	resp, err = js.etcdHelper.Lease().Grant(ctx, 2)
	if err != nil {
		return
	}
	_, err = js.etcdHelper.KV().Put(ctx, jobName, "", clientv3.WithLease(resp.ID))
	if err != nil {
		logger.Errorf("Kill job %s failed, err: %v", jobName, err)
		return
	}
	return
}

func newJobService() *JobService {
	etcdHelper, err := dal.NewEtcdHelper()
	if err != nil {
		panic(err)
	}
	return &JobService{
		etcdHelper: etcdHelper,
	}
}
