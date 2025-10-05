package main

import (
	"flag"
	"go-crontab/common/config"
	. "go-crontab/master/config"
	"go-crontab/master/server"
	"go-crontab/master/service"
)

func main() {
	loadConfig()

	service.Init()

	srv := server.NewServer("0.0.0.0", Cfg.WebServer.Port, Cfg.WebServer.ReadTimeout, Cfg.WebServer.WriteTimeout)

	go srv.ListenAndServe()

	select {}
}

// 不需要，默认就是线程数等于CPU核心数
// func initEnv() {
// 	// 限定线程数量和CPU核心数一致，避免太多线程抢占
// 	runtime.GOMAXPROCS(runtime.NumCPU())
// }

var configFile string

func loadConfig() {
	flag.StringVar(&configFile, "config", "./config.yaml", "config file path")
	flag.Parse()

	Cfg = &Config{}
	config.MustLoad(configFile, Cfg)
}
