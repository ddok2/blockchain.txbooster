package common

import (
	"io/ioutil"
	"path/filepath"

	"gopkg.in/yaml.v2"
)

var config *Config

type Config struct {
	Fabric struct {
		ChainCodeInstall bool   `yaml:"chainCodeInstall"`
		OrdererID        string `yaml:"ordererID"`
		ChannelID        string `yaml:"channelID"`
		ChannelConfig    string `yaml:"channelConfig"`
		ChainCodeID      string `yaml:"chainCodeID"`
		ChainCodePath    string `yaml:"chainCodePath"`
		OrgAdmin         string `yaml:"orgAdmin"`
		OrgName          string `yaml:"orgName"`
		ConfigFile       string `yaml:"configFile"`
		UserName         string `yaml:"userName"`
	}
	Dex struct {
		AdminWalletId string `yaml:"adminWalletId"`
		TrashWalletId string `yaml:"trashWalletId"`
	}
	Kafka struct {
		Version          string `yaml:"version"`
		Brokers          string `yaml:"brokers"`
		Topics           string `yaml:"topics"`
		ProducerClientID string `yaml:"producerClientID"`
		ConsumerClientID string `yaml:"consumerClientID"`
		ConsumerGroupID  string `yaml:"consumerGroupID"`
		OffsetOldest     bool   `yaml:"offsetOldest"`
		LogOutput        bool   `yaml:"logOutput"`
	}
	MongoDb struct {
		Ip         string `yaml:"ip"`
		Port       string `yaml:"port"`
		Database   string `yaml:"database"`
		Collection string `yaml:"collection"`
	}
	Batch struct {
		Count         int   `yaml:"count"`
		LingerMs      int64 `yaml:"lingerMs"`
		MaxBytesPerTx int   `yaml:"maxBytesPerTx"`
	}
	Queue struct {
		Count int `yaml:"count"`
	}
}

func NewConfig() *Config {
	if config == nil {
		config = new(Config)
	}

	return config
}

func LoadConfig() (*Config, error) {

	filename, _ := filepath.Abs("./configs/booster.yaml")
	yamlFile, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var conf Config

	err = yaml.Unmarshal(yamlFile, &conf)
	if err != nil {
		return nil, err
	}

	config = &conf

	return &conf, nil
}
