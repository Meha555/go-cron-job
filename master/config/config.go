package config

import (
	"go-crontab/common/config"
	"time"
)

var Cfg *Config

type Config struct {
	WebServer WebServerConfig      `yaml:"web_server"`
	Etcd      config.EtcdConfig    `yaml:"etcd"`
	MongoDb   config.MongoDbConfig `yaml:"mongodb"`
}

type WebServerConfig struct {
	Port         string        `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	Webroot      string        `yaml:"webroot"`
}
