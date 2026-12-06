package config

type Config struct {
	Requests []RequestConfig `mapstructure:"requests"`
}
