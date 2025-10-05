package config

import (
	"os"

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
