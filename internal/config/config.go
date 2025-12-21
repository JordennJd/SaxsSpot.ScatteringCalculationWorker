package config

import (
	"fmt"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
	"log"
	"os"
)

type Config struct {
	NanosystemClient ClientOptions
}

func LoadConfig() {
	_ = godotenv.Load()

	env := os.Getenv("APP_ENV")
	log.Println("APP_ENV:", env)
	if env == "Dev" {
		viper.SetConfigName("config")
	}
	if env == "Docker" {
		viper.SetConfigName("config_docker")
	}
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}
}

func GetClientOptions() ClientOptions {
	opt := ClientOptions{}
	config := viper.Sub("nanosystem-service")
	opt.UseMock = config.GetBool("use-mock")
	opt.BaseURL = config.GetString("base-url")
	opt.APIKey = config.GetString("api-key")
	opt.Timeout = config.GetInt("timeout")
	opt.RetryCount = config.GetInt("retry-count")

	return opt
}

func GetKafkaOptions() (*KafkaOptions, error) {
	config := viper.Sub("kafka")
	if config == nil {
		return nil, fmt.Errorf("config section 'kafka' not found")
	}

	opts := &KafkaOptions{
		Brokers:     config.GetStringSlice("brokers"),
		GroupID:     config.GetString("group"),
		Topic:       config.GetString("topic"),
		ResultTopic: config.GetString("result-topic"),
	}
	if len(opts.Brokers) == 0 {
		return nil, fmt.Errorf("at least one Kafka broker must be specified")
	}
	if opts.Topic == "" {
		return nil, fmt.Errorf("kafka topic is required")
	}

	return opts, nil
}

func GetTrackerOptions() (*TrackerOptions, error) {
	config := viper.Sub("tracker")
	if config == nil {
		return nil, fmt.Errorf("config section 'tracker' not found")
	}

	url := config.GetString("url")
	// Remove http:// or https:// prefix from URL for gRPC
	// gRPC addresses should be in format "host:port" without protocol
	if len(url) > 7 && url[:7] == "http://" {
		url = url[7:]
	} else if len(url) > 8 && url[:8] == "https://" {
		url = url[8:]
	}

	opts := &TrackerOptions{
		Mock:  config.GetBool("mock"),
		URL:   url,
		SSL:   config.GetBool("ssl"),
		Token: config.GetString("token"),
	}

	return opts, nil
}
