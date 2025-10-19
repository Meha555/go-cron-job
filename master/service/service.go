package service

import (
	"github.com/Meha555/go-tinylog"
)

var (
	logger *tinylog.Logger
	// 这几个Service作为单例使用，因为master不会出现高并发地读写，所以不必出现多份和ETCD/MongoDB的连接
	// 当然也可以像传统MVC家狗一样，每次请求都new一个，或者由controller中创建一个
	JobSrv    *JobService
	WorkerSrv *WorkerService
	LogSrv    *LogService
)

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "job manager", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}

func Init() {
	// JobService和WorkerService虽然都需要连接ETCD，但是他们属于不同的服务，而不同的服务之间不应该产生过多的依赖关系，所以他们各自创建一个clientv3.Client，而不是共享一个
	JobSrv = newJobService()
	WorkerSrv = newWorkerService()
	LogSrv = newLogService()
}
