package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	KafkaBrokers   = "kafka-brokers"
	RedisHost      = "redis-host"
	RedisPassword  = "redis-password"
	PolygonRpcURL  = "polygon-rpc-url"
	ArbitrumRpcURL = "arbitrum-rpc-url"
	OptimismRpcURL = "optimism-rpc-url"
)

var conf *Config

type Config struct {
	KafkaBrokers  string `yaml:"kafka-brokers"`
	RedisHost     string `yaml:"redis-host"`
	RedisPassword string
	Endpoints     struct {
		PolygonRpcURL  string `yaml:"polygon-rpc-url"`
		ArbitrumRpcURL string `yaml:"arbitrum-rpc-url"`
		OptimismRpcURL string `yaml:"optimism-rpc-url"`
	} `yaml:"endpoints"`
}

func Init() error {
	ENV := os.Getenv("ENV")

	body, err := os.ReadFile(fmt.Sprintf("./configs/values_%s.yaml", strings.ToLower(ENV)))
	if err != nil {
		return err
	}

	err = yaml.Unmarshal(body, &conf)

	conf.RedisPassword = os.Getenv("REDIS_PASSWORD")

	return err
}

func Get(key string) interface{} {
	switch key {
	case KafkaBrokers:
		return strings.Split(conf.KafkaBrokers, ",")
	case RedisHost:
		return conf.RedisHost
	case RedisPassword:
		return conf.RedisPassword
	case PolygonRpcURL:
		return conf.Endpoints.PolygonRpcURL
	case ArbitrumRpcURL:
		return conf.Endpoints.ArbitrumRpcURL
	case OptimismRpcURL:
		return conf.Endpoints.OptimismRpcURL
	default:
		panic(ErrConfigNotFoundByKey(key))
	}
}
