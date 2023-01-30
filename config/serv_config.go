package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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

type ProjectRestrictCfg struct {
	MaxOpenChannel   uint32 `yaml:"maxOpenChannel"`
	MaxMemberCount   uint32 `yaml:"maxMemberCount"`
	MaxDocSpaceCount uint32 `yaml:"maxDocSpaceCount"`
	MaxDocCount      uint32 `yaml:"maxDocCount"`
}

type FsRestrictCfg struct {
	HasTtl            bool   `yaml:"hasTtl"`
	TtlStr            string `yaml:"ttl"`
	TtlValue          uint32
	MaxFileSizeStr    string `yaml:"maxFileSize"`
	MaxFileSize       uint32
	TotalSizeStr      string `yaml:"totalSize"`
	TotalSize         uint64
	AutoRemoveOldFile bool `yaml:"autoRemoveOldFile"`
}

func (cfg *FsRestrictCfg) CalcValue() error {
	if cfg.HasTtl {
		multi := uint32(1)
		//处理ttl,只支持天，小时，分钟和秒
		ttlStr := strings.ToLower(cfg.TtlStr)
		if strings.HasSuffix(ttlStr, "d") {
			multi = 3600 * 24
			ttlStr = strings.ReplaceAll(ttlStr, "d", "")
		} else if strings.HasSuffix(ttlStr, "h") {
			multi = 3600
			ttlStr = strings.ReplaceAll(ttlStr, "h", "")
		} else if strings.HasSuffix(ttlStr, "m") {
			multi = 60
			ttlStr = strings.ReplaceAll(ttlStr, "m", "")
		} else if strings.HasSuffix(ttlStr, "s") {
			multi = 1
			ttlStr = strings.ReplaceAll(ttlStr, "s", "")
		}
		v, err := strconv.Atoi(ttlStr)
		if err != nil {
			return err
		}
		if v <= 0 {
			return errors.New("wrong ttl value")
		}
		cfg.TtlValue = uint32(v) * multi
	}
	maxFileSize, err := cfg.calcSizeStr(cfg.MaxFileSizeStr)
	if err != nil {
		return err
	}
	cfg.MaxFileSize = uint32(maxFileSize)
	cfg.TotalSize, err = cfg.calcSizeStr(cfg.TotalSizeStr)
	if err != nil {
		return err
	}
	return nil
}

func (cfg *FsRestrictCfg) calcSizeStr(sizeStr string) (uint64, error) {
	sizeStr = strings.ToLower(sizeStr)
	multi := int64(1)
	//只支持G，M，K，B
	if strings.HasSuffix(sizeStr, "b") {
		multi = 1
		sizeStr = strings.ReplaceAll(sizeStr, "b", "")
	} else if strings.HasSuffix(sizeStr, "k") {
		multi = 1000
		sizeStr = strings.ReplaceAll(sizeStr, "k", "")
	} else if strings.HasSuffix(sizeStr, "m") {
		multi = 1000 * 1000
		sizeStr = strings.ReplaceAll(sizeStr, "m", "")
	} else if strings.HasSuffix(sizeStr, "g") {
		multi = 1000 * 1000 * 1000
		sizeStr = strings.ReplaceAll(sizeStr, "g", "")
	}
	v, err := strconv.ParseInt(sizeStr, 10, 64)
	if err != nil {
		return 0, err
	}
	if v <= 0 {
		return 0, errors.New("wrong size value")
	}
	return uint64(v * multi), nil
}

type RestrictCfg struct {
	Project    *ProjectRestrictCfg `yaml:"project"`
	ProjectFs  *FsRestrictCfg      `yaml:"projectFs"`
	ChannelFs  *FsRestrictCfg      `yaml:"channelFs"`
	SnapShotFs *FsRestrictCfg      `yaml:"snapShotFs"`
	IssueFs    *FsRestrictCfg      `yaml:"issueFs"`
	DocFs      *FsRestrictCfg      `yaml:"docFs"`
}

func (cfg *RestrictCfg) CalcValue() error {
	if cfg.ProjectFs != nil {
		err := cfg.ProjectFs.CalcValue()
		if err != nil {
			return err
		}
	}
	if cfg.ChannelFs != nil {
		err := cfg.ChannelFs.CalcValue()
		if err != nil {
			return err
		}
	}
	if cfg.SnapShotFs != nil {
		err := cfg.SnapShotFs.CalcValue()
		if err != nil {
			return err
		}
	}
	if cfg.IssueFs != nil {
		err := cfg.IssueFs.CalcValue()
		if err != nil {
			return err
		}
	}
	if cfg.DocFs != nil {
		err := cfg.DocFs.CalcValue()
		if err != nil {
			return err
		}
	}
	return nil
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
	BrokerAddr  string `yaml:"brokerAddr"`
	ServerAddr  string `yaml:"serverAddr"`
	CanInvite   bool   `yaml:"canInvite"`
	CanRegister bool   `yaml:"canRegister"`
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
	Restrict   RestrictCfg `yaml:"restrict"`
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
	err = servCfg.Restrict.CalcValue()
	if err != nil {
		return nil, err
	}
	err = servCfg.Admin.AdjustPath(fileName)
	if err != nil {
		return nil, err
	}
	return servCfg, nil
}
