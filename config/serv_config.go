package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v2"
)

type MongoCfg struct {
	Url      string `yaml:"url"`
	DataBase string `yaml:"dataBase"`
}

type EmitterCfg struct {
	Urls      []string `yaml:"urls"`
	SecretKey string   `yaml:"secretKey"`
}

type RedisCfg struct {
	Addr     string `yaml:"addr"`
	PassWord string `yaml:"passWord"`
}

type ExtensionServerCfg struct {
	RemoteAddr string `yaml:"remoteAddr"`
}
type EsCfg struct {
	Addrs    []string `yaml:"addrs"`
	UserName string   `yaml:"userName"`
	Password string   `yaml:"password"`
}

type DataBaseCfg struct {
	Mongo       MongoCfg           `yaml:"mongo"`
	Emitter     EmitterCfg         `yaml:"emitter"`
	FileStore   ExtensionServerCfg `yaml:"fileStore"`
	Redis       RedisCfg           `yaml:"redis"`
	Mail        ExtensionServerCfg `yaml:"mail"`
	Sms         ExtensionServerCfg `yaml:"sms"`
	GenTestCode ExtensionServerCfg `yaml:"genTestCode"`
	Es          EsCfg              `yaml:"es"`
}

type ClientCfg struct {
	BrokerAddr              string `yaml:"brokerAddr"`
	ServerAddr              string `yaml:"serverAddr"`
	CanInvite               bool   `yaml:"canInvite"`
	CanRegister             bool   `yaml:"canRegister"`
	EnablePubAppStore       bool   `yaml:"enablePubAppStore"`
	EnablePubBookStore      bool   `yaml:"enablePubBookStore"`
	EnablePubDockerTemplate bool   `yaml:"enablePubDockerTemplate"`
	EnableRss               bool   `yaml:"enableRss"`
	EnablePubSearch         bool   `yaml:"enablePubSearch"`
}

type LoggingCfg struct {
	Grpc    string `yaml:"grpc"`
	Task    string `yaml:"task"`
	Webhook string `yaml:"webhook"`
	Search  string `yaml:"search"`
	Reg     string `yaml:"reg"`
	Mqtt    string `yaml:"mqtt"`
}

type AdminCfg struct {
	Enable   bool   `yaml:"enable"`
	UserFile string `yaml:"userFile"`
}

func (cfg *AdminCfg) AdjustPath(baseCfgFileName string) error {
	if !cfg.Enable {
		return nil
	}
	if filepath.IsAbs(cfg.UserFile) {
		return nil
	} else {
		baseDir := filepath.Dir(baseCfgFileName)
		tmpPath := strings.Join([]string{baseDir, cfg.UserFile}, string(os.PathSeparator))
		var err error
		cfg.UserFile, err = filepath.Abs(tmpPath)
		if err != nil {
			return err
		}
		return nil
	}

}

type ServerConfig struct {
	GrpcPort   uint16      `yaml:"grpcPort"`
	HttpPort   uint16      `yaml:"httpPort"`
	MetricPort uint16      `yaml:"metricPort"`
	WebAddr    string      `yaml:"webAddr"`
	Logging    LoggingCfg  `yaml:"logging"`
	DataBase   DataBaseCfg `yaml:"dataBase"`
	ClientCfg  ClientCfg   `yaml:"clientCfg"`
	Admin      AdminCfg    `yaml:"admin"`
}

func ReadConfig(fileName string) (*ServerConfig, error) {
	data, err := os.ReadFile(fileName)
	if err != nil {
		return nil, err
	}
	servCfg := &ServerConfig{}
	err = yaml.Unmarshal(data, servCfg)
	if err != nil {
		return nil, err
	}
	if servCfg.GrpcPort == 0 {
		return nil, fmt.Errorf("miss grpcPort")
	}
	if servCfg.HttpPort == 0 {
		return nil, fmt.Errorf("miss httpPort")
	}
	if servCfg.MetricPort == 0 {
		return nil, fmt.Errorf("miss metricPort")
	}
	err = servCfg.Admin.AdjustPath(fileName)
	if err != nil {
		return nil, err
	}
	return servCfg, nil
}
