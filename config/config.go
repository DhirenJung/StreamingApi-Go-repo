package config

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env        string           `yaml:"env" env:"ENV" env-required:"true" env-default:"production"`
	Storage    string           `yaml:" storage" env:"STORAGE" env-required:"true"`
	HTTPServer HTTPServerConfig `yaml:"http_server"`
	Database   DatabaseConfig   `yaml:"database"`
}
type HTTPServerConfig struct {
	Address string `yaml:"address" env:"HTTP_SERVER_ADDRESS" env-required:"true" env-default:"localhost:8080"`
}
type DatabaseConfig struct {
	Host     string `yaml:"host" env:"DB_HOST" env_required:"true" env-default:"localhost" mapstructure:"host"`
	Port     string `yaml:"port" env:"DB_PORT" env_required:"true" env-default:"5432" mapstructure:"port"`
	User     string `yaml:"user" env:"DB_USER" env_required:"true" env_default:"postgres" mapstructure:"user"`
	Password string `yaml:"password" env:"DB_PASSWORD" env_required:"true" env_default:"password" mapstructure:"password"`
	Name     string `yaml:"name" env:"DB_NAME" env_required:"true" env_default:"mydb" mapstructure:"name"`
	SSLMode  string `yaml:"sslmode" env:"DB_SSLMODE" env_required:"true" env_default:"disable" mapstructure:"sslmode"`
}

func MustLoadConfig() *Config {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	// try new env
	if configPath == "" {
		flags := flag.String("config", " ", "path to config file")
		flag.Parse()
		configPath = *flags
		if configPath == "" {
			log.Fatal("config path is required")

		}

	}
	// check if file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("config file doesnot exist: %s", configPath)
	}
	// read config file
	var config Config
	err := cleanenv.ReadConfig(configPath, &config)
	if err != nil {
		fmt.Printf("failed to read config file : %s", err.Error())
	}
	return &config
}
