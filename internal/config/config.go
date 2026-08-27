package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address         string
	DataPath        string
	LogLevel        string
	WorkerInterval  time.Duration
	SeedDemo        bool
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

func Load() (Config, error) {
	config := Config{Address: value("YUNBIAN_ADDR", "127.0.0.1:8080"), DataPath: value("YUNBIAN_DATA_PATH", "./data/yunbian.json"), LogLevel: value("YUNBIAN_LOG_LEVEL", "info"), ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, ShutdownTimeout: 10 * time.Second}
	interval, err := time.ParseDuration(value("YUNBIAN_WORKER_INTERVAL", "2s"))
	if err != nil {
		return Config{}, errors.New("YUNBIAN_WORKER_INTERVAL 不是有效时长")
	}
	config.WorkerInterval = interval
	seed, err := strconv.ParseBool(value("YUNBIAN_SEED_DEMO", "true"))
	if err != nil {
		return Config{}, errors.New("YUNBIAN_SEED_DEMO 必须是布尔值")
	}
	config.SeedDemo = seed
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func value(key, fallback string) string {
	if found := strings.TrimSpace(os.Getenv(key)); found != "" {
		return found
	}
	return fallback
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.Address) == "" {
		return errors.New("监听地址不能为空")
	}
	if strings.TrimSpace(c.DataPath) == "" {
		return errors.New("数据文件路径不能为空")
	}
	if c.WorkerInterval < 100*time.Millisecond || c.WorkerInterval > time.Minute {
		return errors.New("工作器间隔必须在 100ms 到 1m 之间")
	}
	if c.LogLevel != "debug" && c.LogLevel != "info" && c.LogLevel != "warn" && c.LogLevel != "error" {
		return errors.New("日志级别必须是 debug、info、warn 或 error")
	}
	return nil
}
