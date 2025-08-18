package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	defaultConfigName = "service-config" // Название конфига без расширения
)

type AppConfig struct {
	App struct{}
}

type (
	WithViper struct{}
)

type Config struct {
	Postgres PostgresConfig
	Server   ServerConfig
}
type ServerConfig struct {
	Host         string
	Port         string
	LoggingLevel string
}
type PostgresConfig struct {
	Host            string
	Port            string
	User            string
	Password        string
	DB              string
	SSLMode         string
	MaxIdleConns    int
	MaxOpenConns    int32
	ConnMaxLifetime time.Duration
}

func NewWithViper() (Config, error) {
	v := viper.NewWithOptions(viper.ExperimentalBindStruct())
	v.AutomaticEnv()

	if configName := os.Getenv("SUBSCRIPTION_CONFIG_NAME"); configName != "" {
		v.SetConfigName(configName)
	} else {
		v.SetConfigName(defaultConfigName)
	}

	if path := os.Getenv("SUBSCRIPTION_CONFIG_FOLDER"); path != "" {
		v.AddConfigPath(path)
	} else {
		v.AddConfigPath(".") // Система будет искать конфиг в нынешней директории
	}

	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_")) // Необходимо, чтобы переменные окружения могли переписывать значения конфига.

	err := v.ReadInConfig()
	if err != nil {
		return Config{}, fmt.Errorf("reading config with viper: %w", err)
	}

	var cfg Config

	err = v.Unmarshal(&cfg)
	if err != nil {
		return Config{}, fmt.Errorf("unmarshaling data from viper: %w", err)
	}

	return cfg, nil
}
