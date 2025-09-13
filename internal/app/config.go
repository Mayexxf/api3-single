package app

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Environment string `mapstructure:"environment"`
		Debug       bool   `mapstructure:"debug"`
		LogLevel    string `mapstructure:"log_level"`
	} `mapstructure:"app"`
	Managed struct {
		Postgres Database `mapstructure:"postgres"`
		Mail     struct {
			SMTPHost string `mapstructure:"smtp_host"`
			SMTPPort int    `mapstructure:"smtp_port"`
			Username string `mapstructure:"username"`
			Password string `mapstructure:"password"`
		} `mapstructure:"mail"`
	} `mapstructure:"managed"`
	AI struct {
		Vision struct {
			IAMToken string `mapstructure:"iam_token"`
			FolderID string `mapstructure:"folder_id"`
		} `mapstructure:"vision"`
	} `mapstructure:"ai"`
	Dadata struct {
		Token  string `mapstructure:"token"`
		Secret string `mapstructure:"secret"`
	} `mapstructure:"dadata"`
	Api struct {
		OnecURL string `mapstructure:"onec_url"`
	} `mapstructure:"api"`
}

type Database struct {
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	Port     string `mapstructure:"port"`
	Host     string `mapstructure:"host"`
}

func ParseConfig(path string) (*Config, error) {
	viper.AutomaticEnv()
	viper.SetConfigType("yaml")
	viper.SetConfigFile(path)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	config := &Config{}

	return config, viper.Unmarshal(config)
}
