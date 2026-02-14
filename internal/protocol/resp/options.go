package resp

type Option func(*options)

type options struct {
	noTrailing bool
}

func newOptions(opts ...Option) options {
	o := &options{
		noTrailing: false,
	}
	for _, opt := range opts {
		opt(o)
	}

	return *o
}

func WithNoTrailing() Option {
	return func(o *options) {
		o.noTrailing = true
	}
}
