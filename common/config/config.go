package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// 配置格式为YAML

func Load(configFile string, config interface{}) error {
	fileBytes, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}
	if err = yaml.Unmarshal(fileBytes, config); err != nil {
		return err
	}
	return nil
}

func MustLoad(configFile string, config interface{}) {
	if err := Load(configFile, config); err != nil {
		panic(err)
	}
}

type EtcdConfig struct {
	Endpoints   []string      `yaml:"endpoints"`
	DialTimeout time.Duration `yaml:"dial_timeout"`
	Username    string        `yaml:"username,omitempty"`
	Password    string        `yaml:"password,omitempty"`
	JobDir      string        `yaml:"job_dir"`
	KillDir     string        `yaml:"kill_dir"`
	WorkerDir   string        `yaml:"worker_dir"`
}

type MongoDbConfig struct {
	URI            string        `yaml:"uri"`
	ConnectTimeout time.Duration `yaml:"connect_timeout"`
	Database       string        `yaml:"database"`
	Collection     string        `yaml:"collection"`
	OpTimeout      time.Duration `yaml:"op_timeout"`
}
