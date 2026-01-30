package repl

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/internal/net/client"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Role = string

const (
	Master Role = "master"
	Slave  Role = "slave"

	UnknownReplicaID = "?"
)

type Replicator struct {
	*options

	log *slog.Logger

	role   Role
	id     string
	offset int64
}

func NewReplicator(log *slog.Logger, role Role, initialID string, opts ...Option) *Replicator {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	return &Replicator{
		options: o,

		log: log,

		role:   role,
		id:     initialID,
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

func (r *Replicator) ID() string     { return r.id }
func (r *Replicator) Offset() int64  { return r.offset }
func (r *Replicator) IsMaster() bool { return r.role == Master }

func (r *Replicator) Synchronize(ctx context.Context) {
	if r.role == Master {
		return
	}

	r.log.Info("starting synchronization")

	cl, err := client.New(r.masterHost, r.masterPort)
	if err != nil {
		return
	}
	defer cl.Close()

	if err := r.handshake(cl); err != nil {
		r.log.Error("failed to handshake", "err", err)
		return
	}

	// проверяем, что узел master
	// проверяем, что replID совпадает у двух узлом и replOffset от реплики отстает меньше чем cmdBufferSize
	// если отстал, то генерим RDB, пишем len и пишем его кусками
	// если не отстал, то пишем +CONTINUE и пишем все мутирующие команды

	// у реплики это фоновый процесс, который постоянно читает данне и вызывает соответствующие cmd handlers для поддержания консистентности
	// у мастера это постоянно живущие tcp соединения внутри хендлера команды REPL
	return
}

func (r *Replicator) handshake(cl *client.Client) error {
	if err := r.handshakePing(cl); err != nil {
		return err
	}
	if err := r.handshakeReplConfPort(cl); err != nil {
		return err
	}
	if err := r.handshakeReplConfPsync(cl); err != nil {
		return nil
	}
	if err := r.handshakePsync(cl); err != nil {
		return nil
	}

	return nil
}

func (r *Replicator) handshakePing(cl *client.Client) error {
	if err := cl.Send(resp.NewArray([]resp.Value{resp.PingValue})); err != nil {
		return err
	}
	return r.waitResponse(cl, resp.PongValue)
}

func (r *Replicator) handshakeReplConfPort(cl *client.Client) error {
	cmd := []resp.Value{
		resp.NewBulkString("replconf"),
		resp.NewBulkString("listening-port"),
		resp.NewBulkString(strconv.Itoa(r.port)),
	}
	if err := cl.Send(resp.NewArray(cmd)); err != nil {
		return err
	}
	return r.waitResponse(cl, resp.OkValue)
}

func (r *Replicator) handshakeReplConfPsync(cl *client.Client) error {
	cmd := []resp.Value{
		resp.NewBulkString("replconf"),
		resp.NewBulkString("capa"),
		resp.NewBulkString("psync2"),
	}
	if err := cl.Send(resp.NewArray(cmd)); err != nil {
		return err
	}
	return r.waitResponse(cl, resp.OkValue)
}

func (r *Replicator) handshakePsync(cl *client.Client) error {
	cmd := []resp.Value{
		resp.NewBulkString("psync"),
		resp.NewBulkString(r.id),
		resp.NewBulkString("-1"),
	}
	return cl.Send(resp.NewArray(cmd))
}

func (r *Replicator) waitResponse(cl *client.Client, expectedResp resp.Value) error {
	response, err := cl.Recv()
	if err != nil {
		return err
	}
	if response.Type() != expectedResp.Type() || response.String() != expectedResp.String() {
		return fmt.Errorf("unexpected response: %s\n", response.String())
	}
	return nil
}

func (r *Replicator) SubscribeOnMutatingCmds() error {
	return nil
}
