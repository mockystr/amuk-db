package replication

type options struct {
	port       int
	masterHost string
	masterPort int
}

type Option func(*options)

func defaultOptions() *options {
	return &options{
		port:       6379,
		masterHost: "127.0.0.1",
		masterPort: 6379,
	}
}

func WithPort(port int) Option {
	return func(o *options) {
		o.port = port
	}
}

func WithMasterHost(host string) Option {
	return func(o *options) {
		o.masterHost = host
	}
}

func WithMasterPort(port int) Option {
	return func(o *options) {
		o.masterPort = port
	}
}
