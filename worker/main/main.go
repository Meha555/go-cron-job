package main

import (
	"flag"
	"go-crontab/common/config"
	. "go-crontab/worker/config"
	"go-crontab/worker/service"
)

func main() {
	loadConfig()

	jobService := service.NewJobService()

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
