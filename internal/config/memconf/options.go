package memconf

type options struct {
	rdbDir      string
	rdbFileName string
	port        int
}

type Option func(*options)

func defaultOptions() options {
	return options{
		rdbDir:      "local/",
		rdbFileName: "dump.rdb",
		port:        6379,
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

func WithPort(port *int) Option {
	return func(o *options) {
		if port != nil {
			o.port = *port
		}
	}
}
