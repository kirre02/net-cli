package config

type RequestConfig struct {
	Name     string   `mapstructure:"name"`
	URL      string   `mapstructure:"url"`
	Endpoint string   `mapstructure:"endpoint"`
	Method   string   `mapstructure:"method"`
	Headers  []Header `mapstructure:"headers"`
	Body     string   `mapstructure:"body"`
}

type Header struct {
	Key   string `mapstructure:"key"`
	Value string `mapstructure:"value"`
}
