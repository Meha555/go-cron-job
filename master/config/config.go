package config

import "time"

var Cfg *Config

type Config struct {
	WebServer WebServerConfig `yaml:"web_server"`
	Etcd      EtcdConfig      `yaml:"etcd"`
}

type WebServerConfig struct {
	Port         string        `yaml:"port"`
	ReadTimeout  time.Duration `yaml:"read_timeout"`
	WriteTimeout time.Duration `yaml:"write_timeout"`
	Webroot      string        `yaml:"webroot"`
}

type EtcdConfig struct {
	Endpoints   []string      `yaml:"endpoints"`
	DialTimeout time.Duration `yaml:"dial_timeout"`
	Username    string        `yaml:"username,omitempty"`
	Password    string        `yaml:"password,omitempty"`
	JobDir      string        `yaml:"job_dir"`
	KillDir     string        `yaml:"kill_dir"`
}
