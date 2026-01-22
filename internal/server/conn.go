package server

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/codecrafters-io/redis-starter-go/internal/command"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type ConnectionHandler struct {
	reader *resp.Reader
	writer *resp.Writer

	dispatch command.DispatchFunc
}

func NewConnectionHandler(reader *resp.Reader, writer *resp.Writer, dispatch command.DispatchFunc) *ConnectionHandler {
	return &ConnectionHandler{
		reader: reader,
		writer: writer,

		dispatch: dispatch,
	}
}

func (h *ConnectionHandler) Handle(ctx context.Context) error {
	// todo add ctx and quit
	for {
		if err := h.handle(ctx); err != nil {
			// we quit here only if we got read/write errors over connection
			if errors.Is(io.EOF, err) {
				fmt.Println("Connection closed by remote host")
				return nil
			}
			if writeErr := h.writer.WriteError(err); writeErr != nil {
				return writeErr
			}
		}
	}
}

func (h *ConnectionHandler) handle(ctx context.Context) error {
	cmd, err := h.GetIncomingCmd()
	if err != nil {
		return err
	}

	handler, err := h.dispatch(cmd)
	if handler == nil {
		return h.writer.WriteError(err)
	}

	response, err := handler.Handle(ctx, cmd)
	if err != nil {
		return h.writer.WriteError(err)
	}

	err = h.writer.WriteValue(response)
	if err != nil {
		return h.writer.WriteError(err)
	}

	return nil
}

func (h *ConnectionHandler) GetIncomingCmd() ([]resp.Value, error) {
	val, err := h.reader.ReadValue()
	if err != nil {
		return nil, err
	}
	if arr := val.Array(); arr != nil && len(arr) > 0 {
		return arr, nil
	}
	return nil, fmt.Errorf("invalid incoming command")
}
