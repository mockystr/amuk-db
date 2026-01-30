package server

type options struct {
	port int
}

type Option func(*options)

func defaultOptions() options {
	return options{
		port: 6379,
	}
}

func WithPort(port int) Option {
	return func(o *options) {
		o.port = port
	}
}
