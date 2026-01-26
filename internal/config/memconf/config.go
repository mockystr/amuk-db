package memconf

import "path"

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

func (c *Config) RdbDir() string      { return c.rdbDir }
func (c *Config) RdbFileName() string { return c.rdbFileName }
func (c *Config) RdbPath() string     { return path.Join(c.RdbDir(), c.RdbFileName()) }
func (c *Config) Port() int           { return c.port }
