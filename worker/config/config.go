package config

import "time"

var Cfg *Config

type Config struct {
	LogChCap           int           `yaml:"logch_cap"`
	JobEvChCap         int           `yaml:"jobevch_cap"`
	JobResChCap        int           `yaml:"jobresch_cap"`
	BatchCap           int           `yaml:"batch_cap"`
	BatchSubmitTimeout time.Duration `yaml:"batch_submit_timeout"`

	Etcd    EtcdConfig    `yaml:"etcd"`
	MongoDb MongoDbConfig `yaml:"mongodb"`
}

type EtcdConfig struct {
	Endpoints   []string      `yaml:"endpoints"`
	DialTimeout time.Duration `yaml:"dial_timeout"`
	Username    string        `yaml:"username,omitempty"`
	Password    string        `yaml:"password,omitempty"`
	JobDir      string        `yaml:"job_dir"`
	KillDir     string        `yaml:"kill_dir"`
}

type MongoDbConfig struct {
	URI            string        `yaml:"uri"`
	ConnectTimeout time.Duration `yaml:"connect_timeout"`
	Database       string        `yaml:"database"`
	Collection     string        `yaml:"collection"`
	OpTimeout      time.Duration `yaml:"op_timeout"`
}
