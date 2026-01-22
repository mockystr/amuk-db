package config

type Contract interface {
	GetRDBPath() string
	GetDBFileName() string
}
