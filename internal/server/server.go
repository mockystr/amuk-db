package server

import (
	"fmt"
	"net"
	"os"

	"github.com/codecrafters-io/redis-starter-go/internal/resp"
)

type Server struct {
}

func NewServer() *Server {
	return &Server{}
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
	//

	reader := resp.NewReader(netConn)
	for {
		fmt.Println(reader.ReadValue())
	}

	//connHandler := NewConnectionHandler(
	//	resp.NewReader(netConn),
	//	resp.NewWriter(netConn),
	//	map[string]handlers.CmdHandler{
	//		"ECHO": handlers.NewEchoHandler(),
	//	},
	//)
	//return connHandler.Handle()
}
