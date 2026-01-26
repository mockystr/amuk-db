package config

type Contract interface {
	RdbDir() string
	RdbFileName() string
	RdbPath() string
	Port() int
}
