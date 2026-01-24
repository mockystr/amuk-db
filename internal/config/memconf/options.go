package memconf

type options struct {
	rdbDir      string
	rdbFileName string
}

type Option func(*options)

func defaultOptions() options {
	return options{
		rdbDir:      "local/",
		rdbFileName: "dump.rdb",
	}
}

func WithRDBPath(path *string) Option {
	return func(o *options) {
		if path != nil {
			o.rdbDir = *path
		}
	}
}

func WithDBFileName(dbFileName *string) Option {
	return func(o *options) {
		if dbFileName != nil {
			o.rdbFileName = *dbFileName
		}
	}
}
