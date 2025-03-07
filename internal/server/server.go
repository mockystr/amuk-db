package server

import (
	"fmt"
	"net"
	"os"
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
	//buf := make([]byte, 1024)
	//_, err := netConn.Read(buf)
	//if err != nil {
	//	fmt.Println("Error reading from connection: ", err.Error())
	//}
	//fmt.Println("Received message: ", string(buf))

	//_, err = netConn.Write([]byte("+PONG\r\n"))
	//if err != nil {
	//	fmt.Println("Failed to write pong: ", err.Error())
	//}

	for i := 0; i < 5; i++ {
		//b := make([]byte, 1024)
		var b []byte
		_, err := netConn.Read(b)
		if err != nil {
			return err
		}
		fmt.Println("got", string(b))
	}
	return nil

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
	//connHandler := NewConnectionHandler(
	//	resp.NewReader(netConn),
	//	resp.NewWriter(netConn),
	//	map[string]handlers.CmdHandler{
	//		"ECHO": handlers.NewEchoHandler(),
	//	},
	//)
	//return connHandler.Handle()
}
