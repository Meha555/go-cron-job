package main

import (
	"context"
	"flag"
	"go-crontab/common/config"
	"go-crontab/common/model"
	. "go-crontab/worker/config"
	"go-crontab/worker/core"
)

func main() {
	loadConfig()
	workerInfo, err := model.NewWorker()
	if err != nil {
		panic("create worker failed: " + err.Error())
	}

	err = core.Regist.Register(context.Background(), workerInfo)
	if err != nil {
		panic("register worker failed: " + err.Error())
	}
	jobService := core.NewJobService()
	jobService.Start()
	select {}
}

var configFile string

func loadConfig() {
	flag.StringVar(&configFile, "config", "./config.yaml", "config file path")
	flag.Parse()

	Cfg = &Config{}
	config.MustLoad(configFile, Cfg)
}
