package resp

var (
	NullValue = Value{null: true}
	OkValue   = Value{typ: SimpleStringType, str: []byte("OK")}
	PingValue = Value{typ: SimpleStringType, str: []byte("PING")}
	PongValue = Value{typ: SimpleStringType, str: []byte("PONG")}
)

type errProtocol struct {
	msg string
}

func (err errProtocol) Error() string {
	return "Protocol error: " + err.msg
}

func NewBulkString(str string) Value {
	return Value{typ: BulkStringType, str: []byte(str)}
}

func NewArray(arr []Value) Value {
	return Value{typ: ArrayType, array: arr}
}
