package server

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type ConnectionHandler struct {
	dispatch command.DispatchFunc
}

func NewConnectionHandler(dispatch command.DispatchFunc) *ConnectionHandler {
	return &ConnectionHandler{
		dispatch: dispatch,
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
	cmd, err := h.GetIncomingCmd(reader)
	if err != nil {
		return err
	}

	handler, err := h.dispatch(cmd)
	if handler == nil {
		return writer.WriteError(err)
	}

	response, err := handler.Handle(ctx, cmd)
	if err != nil {
		return writer.WriteError(err)
	}

	if response.Type() == resp.SequenceType {
		for _, responsePart := range response.Array() {
			err = writer.WriteValue(responsePart)
			if err != nil {
				return writer.WriteError(err)
			}
		}
	} else {
		err = writer.WriteValue(response)
		if err != nil {
			return writer.WriteError(err)
		}
	}

	return nil
}

func (h *ConnectionHandler) GetIncomingCmd(reader *resp.Reader) ([]resp.Value, error) {
	val, err := reader.ReadValue()
	if err != nil {
		return nil, err
	}
	if arr := val.Array(); arr != nil && len(arr) > 0 {
		return arr, nil
	}
	return nil, fmt.Errorf("invalid incoming command")
}
