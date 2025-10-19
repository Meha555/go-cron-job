package dal

import (
	"go-cron-job/master/dal/mongodb"

	"github.com/Meha555/go-tinylog"
)

var logger *tinylog.Logger

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "dal", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}

func Init() {
	var err error
	if err = mongodb.InitMongoDB(); err != nil {
		panic(err)
	}
}
