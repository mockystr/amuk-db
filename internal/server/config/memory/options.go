package memory

import "github.com/codecrafters-io/redis-starter-go/internal/server/config"

type options struct {
	RDBPath    string
	DBFileName string
}

type Option func(*options)

func defaultOptions() options {
	return options{
		RDBPath:    "local/",
		DBFileName: "dump.rdb",
	}
}

func WithRDBPath(path string) Option {
	return func(o *options) {
		// todo придумать что-то нормальное, а не такой позорный костыль
		if path != config.UseDefault {
			o.RDBPath = path
		}
	}
}

func WithDBFileName(dbFileName string) Option {
	return func(o *options) {
		if dbFileName != config.UseDefault {
			o.DBFileName = dbFileName
		}
	}
}
