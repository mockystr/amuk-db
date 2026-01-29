package repl

type Role = string

const (
	Master  Role = "master"
	Replica Role = "replica"

	UnknownReplicaID = "?"
)

type Replicator struct {
	role   Role
	id     string
	offset int64
}

func NewReplicator(role Role, id string) *Replicator {
	return &Replicator{
		role:   role,
		id:     id,
		offset: 0,
	}
}

func (r *Replicator) Info() *Info {
	return &Info{
		Role:   r.role,
		ID:     r.id,
		Offset: r.offset,
	}
}

func (r *Replicator) ID() string    { return r.id }
func (r *Replicator) Offset() int64 { return r.offset }

func (r *Replicator) ConnectRequest() Role {
	// проверяем, что узел master
	// проверяем, что replID совпадает у двух узлом и replOffset от реплики отстает меньше чем cmdBufferSize
	// если отстал, то генерим RDB, пишем len и пишем его кусками
	// если не отстал, то пишем +CONTINUE и пишем все мутирующие команды

	// у реплики это фоновый процесс, который постоянно читает данне и вызывает соответствующие cmd handlers для поддержания консистентности
	// у мастера это постоянно живущие tcp соединения внутри хендлера команды REPL
	return ""
}

func (r *Replicator) SubscribeOnMutatingCmds() error {
	return nil
}
