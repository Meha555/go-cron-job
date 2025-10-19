package manager

import "github.com/Meha555/go-tinylog"

var logger *tinylog.Logger

func init() {
	var err error
	logger, err = tinylog.NewStdLogger(tinylog.LevelDebug, "manager", "[%t] [%c %l] [%f:%C:%L:%g] %m", false, tinylog.Lcolored)
	if err != nil {
		panic(err)
	}
}
