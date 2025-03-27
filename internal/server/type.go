package server

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/internal/handlers"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type CmdRegistry = map[string]handlers.CmdHandler

type ConnectionHandler struct {
	reader *resp.Reader
	writer *resp.Writer

	cmdRegistry CmdRegistry
}

func NewConnectionHandler(reader *resp.Reader, writer *resp.Writer, cmdRegistry CmdRegistry) *ConnectionHandler {
	return &ConnectionHandler{
		reader: reader,
		writer: writer,

		cmdRegistry: cmdRegistry,
	}
}

func (h *ConnectionHandler) Handle() error {
	for {
		err := h.handle()
		if err != nil {
			return err
		}
	}
}

func (h *ConnectionHandler) handle() error {
	cmd, err := h.GetIncomingCmd()
	if err != nil {
		if errors.Is(io.EOF, err) {
			return nil
		}
		return h.writer.WriteError(err)
	}

	handler, err := h.getCmdHandler(cmd)
	if handler == nil {
		return h.writer.WriteError(err)
	}

	response, err := handler.Handle(cmd)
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

func (h *ConnectionHandler) getCmdHandler(cmd []resp.Value) (handlers.CmdHandler, error) {
	if cmdHandler, ok := h.cmdRegistry[strings.ToUpper(cmd[0].String())]; ok {
		return cmdHandler, nil
	}
	if cmdHandler, ok := h.cmdRegistry[strings.ToUpper(cmd[0].String()+cmd[1].String())]; ok {
		return cmdHandler, nil
	}
	return nil, fmt.Errorf("unknown command: %s", cmd)
}
