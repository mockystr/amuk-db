package resp

type errProtocol struct {
	msg string
}

func (err errProtocol) Error() string {
	return "Protocol error: " + err.msg
}

var (
	NullValue = Value{null: true}
	OkValue   = Value{typ: SimpleStringType, str: []byte("OK")}
	PongValue = Value{typ: BulkStringType, str: []byte("PONG")}
)
