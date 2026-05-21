package utils

import (
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	NET struct {
		Port int
	}
    SMTP struct {
        Host     string
        Port     int
        Email    string
        Password string
    }
    JWT struct {
        Secret string
    }
}

var AppConfig Config

func LoadConfig() {
    viper.SetConfigFile("config.yaml") // 配置文件路径
    err := viper.ReadInConfig()
    if err != nil {
        log.Fatalf("读取配置失败: %v", err)
    }

    err = viper.Unmarshal(&AppConfig)
    if err != nil {
        log.Fatalf("配置解析失败: %v", err)
    }
}