package main

import (
	"flag"
	"go-cron-job/common/config"
	. "go-cron-job/master/config"
	"go-cron-job/master/dal"
	"go-cron-job/master/service"
)

// 限定模块的初始化顺序，避免依赖init函数的调用顺序导致的问题
func Init() {
	loadConfig()
	dal.Init()
	service.Init()
}

var configFile string

func loadConfig() {
	flag.StringVar(&configFile, "config", "./master.yaml", "config file path")
	flag.Parse()

	Cfg = &Config{}
	config.MustLoad(configFile, Cfg)
}
