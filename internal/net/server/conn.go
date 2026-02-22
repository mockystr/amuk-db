package server

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
	"github.com/codecrafters-io/redis-starter-go/internal/replication"
)

type ConnectionHandler struct {
	replManager *replication.Manager
	dispatch    command.DispatchFunc
}

func NewConnectionHandler(replManager *replication.Manager, dispatch command.DispatchFunc) *ConnectionHandler {
	return &ConnectionHandler{
		replManager: replManager,
		dispatch:    dispatch,
	}
}

func (h *ConnectionHandler) Handle(ctx context.Context, reader *resp.Reader, writer *resp.Writer) error {
	// todo add ctx and quit
	for {
		if err := h.handle(ctx, reader, writer); err != nil {
			// we quit here only if we got read/write errors over connection
			if errors.Is(io.EOF, err) {
				fmt.Println("Connection closed by remote host")
				return nil
			}
			if writeErr := writer.WriteError(err); writeErr != nil {
				return writeErr
			}
		}
	}
}

func (h *ConnectionHandler) handle(ctx context.Context, reader *resp.Reader, writer *resp.Writer) error {
	inCmd, err := h.GetIncomingCmd(reader)
	if err != nil {
		return err
	}
	handler, err := h.dispatch(inCmd)
	if handler == nil {
		return writer.WriteError(err)
	}

	switch handler := handler.(type) {
	case command.UnaryHandler:
		response, err := handler.Unary(ctx, inCmd)
		fmt.Printf("going to send response %v\n", response)
		if err != nil {
			return writer.WriteError(err)
		}

		err = writer.WriteValue(response)
		if err != nil {
			return writer.WriteError(err)
		}
	case command.StreamHandler:
		connStream := newStream(writer)
		err := handler.Stream(ctx, inCmd, &connStream)
		if err != nil {
			return writer.WriteError(err)
		}
	default:
		return writer.WriteError(fmt.Errorf("unexpected handler type: %T", handler))
	}

	if handler.IsMutating(inCmd) {
		h.replManager.SpreadMutatingCmd(resp.NewArray(inCmd))
	}

	return nil
}

func (h *ConnectionHandler) GetIncomingCmd(reader *resp.Reader) ([]resp.Value, error) {
	val, err := reader.ReadValue(true)
	if err != nil {
		return nil, err
	}
	if arr := val.Array(); arr != nil && len(arr) > 0 {
		return arr, nil
	}
	return nil, fmt.Errorf("invalid incoming command")
}
