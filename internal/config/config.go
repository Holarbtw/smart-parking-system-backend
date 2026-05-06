package config

import (
	"fmt"
	"sync"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Port string `env:"SERVER_PORT" env-default:"8080"`
	DB   struct {
		User     string `env:"DB_USER" env-required:"true"`
		Password string `env:"DB_PASSWORD" env-required:"true"`
		Host     string `env:"DB_HOST" env-default:"db"`
		Port     string `env:"DB_PORT" env-default:"5432"`
		Name     string `env:"DB_NAME" env-default:"db"`
	}
	JWTSecret string `env:"JWT_SECRET"`
}

var config *Config
var once sync.Once

func GetConfig() *Config {
	once.Do(func() {
		config = &Config{}
		_ = cleanenv.ReadConfig(".env", config)

		err := cleanenv.ReadEnv(config)
		if err != nil {
			fmt.Printf("Warning: .env file not found or invalid: %v. Using ENV variables.\n", err)
		}
	})
	return config
}
