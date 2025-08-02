package config

type ClientOptions struct {
	UseMock    bool   `mapstructure:"useMock"`
	BaseURL    string `mapstructure:"baseUrl"`
	APIKey     string `mapstructure:"apiKey"`
	Timeout    int    `mapstructure:"timeout"`
	RetryCount int    `mapstructure:"retryCount"`
}
