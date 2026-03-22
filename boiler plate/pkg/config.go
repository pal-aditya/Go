package pkg

import (
	"flag"
	"log"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Http struct {
	Addr string `yaml:"addr" env-required:"true"`
}

type Localconfig struct {
	Db   string `yaml:"db" env-required:"true"`
	Env  string `yaml:"env" env-required:"true" env-default:"local"`
	Http `yaml:"http" env-required:"true"`
}

func Mustload() *Localconfig {
	var configPath string
	configPath = os.Getenv("CONFIG_PATH")
	if configPath == "" {
		flags := flag.String("config", "", "Path of the config file")
		flag.Parse()
		configPath = *flags

		if configPath == "" {
			log.Fatal("Empty File")
		}
	}
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatal("File does not exist", err.Error())
	}
	var cfg Localconfig
	err := cleanenv.ReadConfig(configPath, &cfg)
	if err != nil {
		log.Fatal("Cannot parse:", err.Error())
	}
	return &cfg
}
