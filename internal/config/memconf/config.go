package memconf

type Config struct {
	options
}

func New(opts ...Option) *Config {
	o := defaultOptions()
	for _, opt := range opts {
		opt(&o)
	}

	return &Config{
		options: o,
	}
}

func (c *Config) GetRDBPath() string {
	return c.RDBPath
}

func (c *Config) GetDBFileName() string {
	return c.RDBFileName
}
