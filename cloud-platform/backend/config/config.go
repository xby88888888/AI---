package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Server   ServerConfig   `json:"server"`
	Database DatabaseConfig `json:"database"`
	JWT      JWTConfig      `json:"jwt"`
	Redis    RedisConfig    `json:"redis"`
}

type ServerConfig struct {
	Port string `json:"port"`
	Mode string `json:"mode"`
}

type DatabaseConfig struct {
	Type     string `json:"type"`
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Name     string `json:"name"`
	File     string `json:"file"`
}

type JWTConfig struct {
	Secret     string `json:"secret"`
	ExpireHour int    `json:"expire_hour"`
}

type RedisConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	Password string `json:"password"`
	DB       int    `json:"db"`
}

var AppConfig *Config

func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{Port: "8080", Mode: "release"},
		Database: DatabaseConfig{
			Type: "sqlite",
			File: "data/ai-cloud.db",
		},
		JWT: JWTConfig{
			Secret:     "ai-cloud-secret-key-change-in-production",
			ExpireHour: 72,
		},
	}
}

func LoadConfig(path string) error {
	AppConfig = defaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, AppConfig); err != nil {
			return err
		}
	}
	return nil
}

func SaveConfig(path string) error {
	data, err := json.MarshalIndent(AppConfig, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
