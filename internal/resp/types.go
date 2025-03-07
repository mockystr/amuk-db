package resp

var nullValue = Value{null: true}

type errProtocol struct {
	msg string
}

func (err errProtocol) Error() string {
	return "Protocol error: " + err.msg
}
