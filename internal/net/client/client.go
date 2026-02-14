package client

import (
	"fmt"
	"net"

	"github.com/codecrafters-io/redis-starter-go/internal/protocol/resp"
)

type Client struct {
	conn   net.Conn
	reader *resp.Reader
	writer *resp.Writer
}

func New(host string, port int) (*Client, error) {
	conn, err := net.Dial("tcp", fmt.Sprintf("%s:%d", host, port))
	if err != nil {
		return nil, err
	}
	return &Client{
		conn:   conn,
		reader: resp.NewReader(conn),
		writer: resp.NewWriter(conn),
	}, nil
}

func (c *Client) Send(cmd resp.Value) error {
	return c.writer.WriteValue(cmd)
}

func (c *Client) Recv(expectTrailing bool) (resp.Value, error) {
	val, err := c.reader.ReadValue(expectTrailing)
	if err != nil {
		return resp.Value{}, err
	}
	return val, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}
