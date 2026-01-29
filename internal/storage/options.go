package storage

type options struct {
	rdbPath string
}

type Option func(*options)

func defaultOptions() options {
	return options{
		rdbPath: "local/dump.rdb",
	}
}

func WithRDBPath(path string) Option {
	return func(o *options) {
		if path != "" {
			o.rdbPath = path
		}
	}
}
