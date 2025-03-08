package server

import (
	"fmt"
	"net"
	"os"

	"github.com/codecrafters-io/redis-starter-go/internal/handlers"
	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Server struct {
	options

	handlers map[string]handlers.CmdHandler
}

func NewServer(opts ...Option) *Server {
	o := newOptions(opts...)
	return &Server{
		options: o,
		handlers: map[string]handlers.CmdHandler{
			"ECHO": handlers.NewEchoHandler(),
			"PING": handlers.NewPingHandler(),
			"GET":  handlers.NewGetHandler(o.repo),
			"SET":  handlers.NewSetHandler(o.repo),
		},
	}
}

func (s *Server) Run() {
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		go func() {
			err := s.handleConn(conn)
			if err != nil {
				fmt.Println("Error handling connection: ", err.Error())
			}
		}()
	}
}

func (s *Server) handleConn(netConn net.Conn) error {
	//defer func() {
	//	if recovered := recover(); recovered != nil {
	//		fmt.Println("Recovered from panic: ", recovered)
	//	}
	//	err := netConn.Close()
	//	if err != nil {
	//		fmt.Println("Error closing connection: ", err.Error())
	//	}
	//}()

	connHandler := NewConnectionHandler(resp.NewReader(netConn), resp.NewWriter(netConn), s.handlers)
	return connHandler.Handle()
}
