package resp

type errProtocol struct {
	msg string
}

func (err errProtocol) Error() string {
	return "Protocol error: " + err.msg
}

var (
	nullValue = Value{null: true}
	PongValue = Value{typ: BulkStringType, str: []byte("PONG")}
)
