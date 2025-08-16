package config

type TrackerOptions struct {
	Mock  bool   `json:"mock" yaml:"mock"`
	URL   string `json:"url" yaml:"url"`
	SSL   bool   `json:"ssl" yaml:"ssl"`
	Token string `json:"token" yaml:"token"`
}
