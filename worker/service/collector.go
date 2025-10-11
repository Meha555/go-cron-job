package service

import (
	"context"
	. "go-crontab/worker/config"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type Submitter interface {
	Submit(bulk *Bulk) error
}

// Bulk 用于缓存Job执行结果，再统一发送
type Bulk struct {
	batch    []interface{}
	capacity int
	// 记录切片中有效数据的下标，用于复用切片的底层数组
	pos int
	// submitTimer用于实现自动提交，避免本地日志滞留太久才发送给mongodb
	submitTimer *time.Timer
}

func NewBulk(capacity int, timeout time.Duration, submitter Submitter) *Bulk {
	b := &Bulk{
		batch:    make([]interface{}, 0, capacity),
		capacity: capacity,
		pos:      0,
	}
	b.submitTimer = time.AfterFunc(timeout, func() {
		submitter.Submit(b)
	})
	return b
}

// Append 向Batch中追加。如果没有装满，则返回true；否则返回false
func (b *Bulk) Append(item interface{}) bool {
	if b.pos >= b.capacity {
		return false
	}
	b.batch[b.pos] = item
	b.pos++
	return true
}

// Deactivate 停止submitTimer
func (b *Bulk) Deactivate() bool {
	return b.submitTimer.Stop()
}

func (b *Bulk) Batch() []interface{} {
	return b.batch[:b.pos]
}

func (b *Bulk) Reset(timeout time.Duration) {
	b.pos = 0
	b.submitTimer.Reset(timeout)
}

// JobLog 任务执行后的日志记录
type JobLog struct {
	Name      string `bson:"name"`
	Command   string `bson:"command"`
	Err       string `bson:"err"`
	Output    string `bson:"output"`
	PlanTime  int64  `bson:"plan_time"`
	RealTime  int64  `bson:"real_time"`
	StartTime int64  `bson:"start_time"`
	EndTime   int64  `bson:"end_time"`
}

type JobCollector struct {
	cli           *mongo.Client
	logCollection *mongo.Collection
	logCh         chan *JobLog
}

func NewCollector(uri string, timeout time.Duration) *JobCollector {
	cli, err := mongo.Connect(context.Background(), options.Client().ApplyURI(uri), options.Client().SetConnectTimeout(timeout))
	if err != nil {
		logger.Errorf("connect to mongo db failed: %v", err)
		return nil
	}
	c := &JobCollector{
		cli:           cli,
		logCollection: cli.Database(Cfg.MongoDb.Database).Collection(Cfg.MongoDb.Collection),
		logCh:         make(chan *JobLog, Cfg.LogChCap),
	}
	go c.doCollect()
	return c
}

func (jc *JobCollector) doCollect() {
	var logBulk *Bulk
	for jobLog := range jc.logCh {
		// 不要立即插入，因为每次插入都是一次网络请求往返+mongodb实例磁盘IO，很耗时
		// jc.logCollection.InsertOne()
		if logBulk == nil {
			logBulk = NewBulk(Cfg.BatchCap, Cfg.BatchSubmitTimeout, jc)
		}
		// 这里处理submitTimer超时提交和JobCollector主动提交的并发提交问题，还可以采用串行化的方案：比如让submitTimer的超时回调不做提交动作，而是通过chan通知JobCollector，然后JobCollector中再统一提交
		// 这里我没有这么实现的原因是，submitTimer本来就需要停止，否则就会重复提交动作（虽然不会重复提交内容）
		if !logBulk.Append(jobLog) {
			if !logBulk.Deactivate() {
				// submitterTimer启动的goroutine已经开始执行，不需要再submit了
				go jc.Submit(logBulk)
			}
			logBulk.Reset(Cfg.BatchSubmitTimeout)
			logBulk.Append(jobLog)
		}
	}
}

func (jc *JobCollector) Submit(bulk *Bulk) error {
	ctx, cancel := context.WithTimeout(context.Background(), Cfg.MongoDb.OpTimeout)
	defer cancel()
	_, err := jc.logCollection.InsertMany(ctx, bulk.Batch())
	return err
}

func (js *JobCollector) SendLog(jobLog *JobLog) {
	select {
	case js.logCh <- jobLog:
	default:
		// 队列满了就丢弃，日志不是很重要
	}
}
