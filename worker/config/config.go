package config

import (
	"go-cron-job/common/config"
	"time"
)

var Cfg *Config

type Config struct {
	LogChCap           int           `yaml:"logch_cap"`
	JobEvChCap         int           `yaml:"jobevch_cap"`
	JobResChCap        int           `yaml:"jobresch_cap"`
	BatchCap           int           `yaml:"batch_cap"`
	BatchSubmitTimeout time.Duration `yaml:"batch_submit_timeout"`

	Etcd    config.EtcdConfig    `yaml:"etcd"`
	MongoDb config.MongoDbConfig `yaml:"mongodb"`
}
