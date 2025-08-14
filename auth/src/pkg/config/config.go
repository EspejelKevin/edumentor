package config

import (
	"log"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	PORT         string `env:"PORT,required,notEmpty"`
	DSN          string `env:"DSN_DB,required,notEmpty"`
	DURATION     int    `env:"DURATION,required,notEmpty"`
	SECRET_KEY   string `env:"SECRET_KEY,required,notEmpty"`
	TIME_FORMAT  string `env:"TIME_FORMAT,required,notEmpty"`
	SERVICE_NAME string `env:"SERVICE_NAME,required,notEmpty"`
}

func NewConfig() *Config {
	var config Config

	if err := env.Parse(&config); err != nil {
		log.Fatalln("error while loading envs")
	}

	return &config
}
