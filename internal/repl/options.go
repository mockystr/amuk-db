package repl

type options struct {
	masterHost string
	masterPort int
}

type Option func(*options)

func defaultOptions() *options {
	return &options{
		masterHost: "127.0.0.1",
		masterPort: 6379,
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
