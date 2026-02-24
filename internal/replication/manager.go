package replication

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/net/client"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/google/uuid"
	"github.com/samber/lo"
)

type Role = string

const (
	Master Role = "master"
	Slave  Role = "slave"

	UnknownReplicaID = "?"
)

type Manager struct {
	*options

	ctx    context.Context
	cancel context.CancelFunc

	log *slog.Logger

	role   Role
	id     string
	offset int

	subscribers *sync.Map
	dispatch    command.DispatchFunc
}

func NewManager(log *slog.Logger, role Role, initialID string, opts ...Option) *Manager {
	o := defaultOptions()
	for _, opt := range opts {
		opt(o)
	}

	ctx, cancel := context.WithCancel(context.Background())

	return &Manager{
		options: o,

		ctx:    ctx,
		cancel: cancel,

		log: log,

		role:   role,
		id:     initialID,
		offset: 0,

		subscribers: &sync.Map{},
	}
}

func (m *Manager) Close() {
	m.cancel()
}

func (m *Manager) SetDispatch(dispatch command.DispatchFunc) {
	m.dispatch = dispatch
}

func (m *Manager) Info() *Info {
	return &Info{
		Role:   m.role,
		ID:     m.id,
		Offset: m.offset,
	}
}

func (m *Manager) ID() string     { return m.id }
func (m *Manager) Offset() int    { return m.offset }
func (m *Manager) IsMaster() bool { return m.role == Master }

func (m *Manager) Synchronize(ctx context.Context) {
	if m.role == Master {
		return
	}

	ctx = context.WithValue(ctx, "replica_port", m.port)
	m.log.InfoContext(ctx, "starting synchronization")

	cl, err := client.New(m.masterHost, m.masterPort)
	if err != nil {
		m.log.ErrorContext(ctx, "failed to connect to master", "error", err)
		return
	}
	defer cl.Close()

	if err := m.handshake(cl); err != nil {
		m.log.ErrorContext(ctx, "failed to handshake", "err", err)
		return
	}

	m.log.InfoContext(ctx, "handshake complete")

	if err = m.applyMutatingCmdsFromMaster(ctx, cl); err != nil {
		m.log.ErrorContext(ctx, "failed to apply mutating commands", "err", err)
	}
	return
}

func (m *Manager) handshake(cl *client.Client) error {
	if err := m.handshakePing(cl); err != nil {
		return err
	}
	if err := m.handshakeReplConfPort(cl); err != nil {
		return err
	}
	if err := m.handshakeReplConfPsync(cl); err != nil {
		return nil
	}
	if err := m.handshakePsync(cl); err != nil {
		return nil
	}

	return nil
}

func (m *Manager) handshakePing(cl *client.Client) error {
	if err := cl.Send(resp.NewArray(resp.PingValue)); err != nil {
		return err
	}
	return m.waitResponse(cl, resp.PongValue)
}

func (m *Manager) handshakeReplConfPort(cl *client.Client) error {
	err := cl.Send(resp.NewArray(
		resp.NewBulkString("replconf"),
		resp.NewBulkString("listening-port"),
		resp.NewBulkString(strconv.Itoa(m.port)),
	))
	if err != nil {
		return err
	}
	return m.waitResponse(cl, resp.OkValue)
}

func (m *Manager) handshakeReplConfPsync(cl *client.Client) error {
	err := cl.Send(resp.NewArray(
		resp.NewBulkString("replconf"),
		resp.NewBulkString("capa"),
		resp.NewBulkString("psync2"),
	))
	if err != nil {
		return err
	}
	return m.waitResponse(cl, resp.OkValue)
}

func (m *Manager) handshakePsync(cl *client.Client) error {
	return cl.Send(resp.NewArray(
		resp.NewBulkString("psync"),
		// always unknown replication id for handshake
		resp.NewBulkString(UnknownReplicaID),
		resp.NewBulkString("-1"),
	))
}

func (m *Manager) waitResponse(cl *client.Client, expectedResp resp.Value) error {
	response, err := cl.Recv(true)
	if err != nil {
		return err
	}
	if response.Type() != expectedResp.Type() || response.String() != expectedResp.String() {
		return fmt.Errorf("unexpected response: %s\n", response.String())
	}
	return nil
}

func (m *Manager) applyMutatingCmdsFromMaster(ctx context.Context, cl *client.Client) error {
	var (
		cmd resp.Value
		err error
	)

	// we expect here fullresync simple string
	cmd, err = cl.Recv(true)
	if err != nil {
		return err
	}
	m.log.InfoContext(ctx, "received command", "cmd", cmd.String())

	// we expect here rdb snapshot without trailing
	cmd, err = cl.Recv(false)
	if err != nil {
		return err
	}
	m.log.InfoContext(ctx, "received command", "cmd", cmd.String())

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		cmd, err = cl.Recv(true)
		if err != nil {
			return err
		}
		m.log.InfoContext(ctx, "received command", "cmd", cmd.String())
		if cmd.Type() != resp.ArrayType {
			m.log.ErrorContext(ctx, "unexpected command type", "cmd", cmd.String())
		}

		inCmd := cmd.Array()
		handler, err := m.dispatch(inCmd)
		if err != nil {
			m.log.ErrorContext(ctx, "failed to dispatch command", "cmd", cmd.String(), "err", err)
			continue
		}

		needToSendResponse := handler.ResponseToMaster(cmd.Array())

		switch handler := handler.(type) {
		case command.UnaryHandler:
			response, err := handler.Unary(ctx, inCmd)
			if err != nil {
				return err
			}

			if needToSendResponse {
				if err := cl.Send(response); err != nil {
					m.log.ErrorContext(ctx, "failed to send response to master", "cmd", cmd.String(), "err", err)
					return err
				}
			}
		default:
			m.log.ErrorContext(ctx, "unexpected handler type", "cmd", cmd.String(), "handler", handler)
			return command.ErrUnknownCommand
		}

		b, err := cmd.Marshal()
		if err != nil {
			m.log.ErrorContext(ctx, "failed to marshal command", "cmd", cmd.String(), "err", err)
			return err
		}

		if handler.IsMutating(inCmd) {
			m.offset += len(b)
		}
	}
}

type SubscriberCallback func(ctx context.Context, val resp.Value, waitResp bool) (resp.Value, error)

func (m *Manager) SubscribeOnMutatingCmds(id uuid.UUID, callback SubscriberCallback) {
	if m.role != Master {
		return
	}

	m.subscribers.Store(id, callback)
	m.log.Info("registered replica", "replica_node_id", id)
}

func (m *Manager) UnsubscribeOnMutatingCmds(id uuid.UUID, reason string) {
	if m.role != Master {
		return
	}

	m.subscribers.Delete(id)
	m.log.Info("unregistered replica", "replica_node_id", id, "reason", reason)
}

func (m *Manager) SpreadMutatingCmd(cmd resp.Value) {
	if m.role != Master {
		return
	}

	m.subscribers.Range(func(k, v interface{}) bool {
		replicaNodeId := k.(uuid.UUID)
		ctx := context.WithValue(m.ctx, "replica_node_id", replicaNodeId.String())
		if _, err := v.(SubscriberCallback)(ctx, cmd, false); err != nil {
			m.UnsubscribeOnMutatingCmds(k.(uuid.UUID), err.Error())
		}
		return true
	})

	m.log.Info("moving offset", "cmd", cmd.String())
	m.offset += len(lo.Must(cmd.Marshal()))
}

func (m *Manager) Wait(ctx context.Context, minReplicasCount int) (int, error) {
	if minReplicasCount <= 0 {
		return 0, nil
	}

	currentOffset := m.offset
	readyCount := 0
	readyReplicasCh := make(chan struct{}, 10)
	//defer close(readyReplicasCh)

	cmd := resp.NewArray(
		resp.NewBulkString("REPLCONF"),
		resp.NewBulkString("GETACK"),
		resp.NewBulkString("*"),
	)

	totalCount := 0
	m.subscribers.Range(func(k, v interface{}) bool {
		totalCount++

		go func() {
			replicaNodeId := k.(uuid.UUID)
			callback := v.(SubscriberCallback)
			ctx = context.WithValue(ctx, "replica_node_id", replicaNodeId.String())
			m.log.InfoContext(ctx, "waiting for replica")

			for {
				select {
				case <-ctx.Done():
					m.log.ErrorContext(ctx, "timed out waiting for replica")
					return
				default:
				}

				res, err := callback(ctx, cmd, true)
				m.log.InfoContext(ctx, "successfully got response from callback", "res", res.String(), "err", err)
				if err != nil {
					return
				}

				arr := res.Array()
				if len(arr) != 3 {
					m.log.ErrorContext(ctx, "unexpected result length, got res", "received", arr)
					return
				}

				replicaOffset := arr[2].Integer()
				if currentOffset <= replicaOffset {
					m.log.InfoContext(ctx, "successfully got replica offset", "replica_offset", replicaOffset)
					readyReplicasCh <- struct{}{}
					return
				}

				m.log.InfoContext(ctx, "replica is behind master. wait before next try", "master_offset", currentOffset, "replica_offset", replicaOffset)
				time.Sleep(5 * time.Millisecond)
			}
		}()
		return true
	})
	m.log.InfoContext(ctx, "waiting replicas", "total_count", totalCount)

	for {
		select {
		case <-ctx.Done():
			return readyCount, ctx.Err()
		case <-readyReplicasCh:
			readyCount++
			if readyCount >= minReplicasCount {
				return readyCount, nil
			}
		}
	}
}
