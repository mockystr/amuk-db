package resp

var (
	NullValue = Value{null: true}
	OkValue   = Value{typ: SimpleStringType, str: []byte("OK")}
	PingValue = Value{typ: BulkStringType, str: []byte("PING")}
	PongValue = Value{typ: SimpleStringType, str: []byte("PONG")}
)

type errProtocol struct {
	msg string
}

func (err errProtocol) Error() string {
	return "Protocol error: " + err.msg
}

func NewSimpleString(str string) Value {
	return Value{typ: SimpleStringType, str: []byte(str)}
}

func NewBulkString(str string, opts ...Option) Value {
	return Value{options: newOptions(opts...), typ: BulkStringType, str: []byte(str)}
}

func NewArray(arr ...Value) Value {
	return Value{typ: ArrayType, array: arr}
}

func NewInteger(i int) Value {
	return Value{typ: IntegerType, integer: i}
}
