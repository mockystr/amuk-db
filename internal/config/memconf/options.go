package memconf

type options struct {
	RDBPath     string
	RDBFileName string
}

type Option func(*options)

func defaultOptions() options {
	return options{
		RDBPath:     "local/",
		RDBFileName: "dump.rdb",
	}
}

func WithRDBPath(path *string) Option {
	return func(o *options) {
		if path != nil {
			o.RDBPath = *path
		}
	}
}

func WithDBFileName(dbFileName *string) Option {
	return func(o *options) {
		if dbFileName != nil {
			o.RDBFileName = *dbFileName
		}
	}
}
