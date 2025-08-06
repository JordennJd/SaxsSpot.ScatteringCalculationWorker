package config

type KafkaOptions struct {
	Brokers     []string `mapstructure:"brokers"`
	GroupID     string   `mapstructure:"group"`
	Topic       string   `mapstructure:"topic"`
	ResultTopic string   `mapstructure:"result-topic"`
}
