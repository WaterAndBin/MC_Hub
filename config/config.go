package config

import (
	"log"

	"github.com/spf13/viper"
)

type HubConfig struct {
	TunnelAddr string               `mapstructure:"TunnelAddr"`
	PublicAddr string               `mapstructure:"PublicAddr"`
	Token      string               `mapstructure:"Token"`
	TLSCert    string               `mapstructure:"TLSCert"`
	TLSKey     string               `mapstructure:"TLSKey"`
	Message    ServiceMessageConfig `mapstructure:"Message"`
}

type ClientConfig struct {
	HubAddr           string `mapstructure:"HubAddr"`
	TargetMC          string `mapstructure:"TargetMC"`
	Token             string `mapstructure:"Token"`
	TLSCert           string `mapstructure:"TLSCert"`
	ReconnectInterval int    `mapstructure:"ReconnectInterval"`
}

type FeishuConfig struct {
	IsSend    bool   `mapstructure:"IsSend"`
	AppId     string `mapstructure:"AppId"`
	AppSecret string `mapstructure:"AppSecret"`
}

type MessageConfig struct {
	Feishu FeishuConfig `mapstructure:"Feishu"`
}

type Config struct {
	Hub     HubConfig     `mapstructure:"Hub"`
	Client  ClientConfig  `mapstructure:"Client"`
	Message MessageConfig `mapstructure:"Message"`
}

type FeishuReceiveConfig struct {
	ReceiveId string `mapstructure:"ReceiveId"`
}

type ServiceMessageConfig struct {
	Feishu FeishuReceiveConfig `mapstructure:"Feishu"`
}

// 全局配置
var Cfg *Config

func Load(path string) error {
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err != nil {
		log.Fatalf("[Config] 读取配置失败: %v", err)
		return err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("[Config] 解析配置失败: %v", err)
		return err
	}

	Cfg = &cfg
	return nil
}
