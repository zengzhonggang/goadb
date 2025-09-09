package adb

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"
)

type ADBConnection struct {
	conn    net.Conn      // 网络连接
	timeout time.Duration // 超时时间

	host string
	port int
	ctx  context.Context
}

func NewADBConnection(ctx context.Context, host string, port int, timeout time.Duration) (*ADBConnection, error) {
	addr := fmt.Sprintf("%s:%d", host, port)
	dialer := &net.Dialer{
		Timeout: timeout,
	}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, errors.New("Failed to connect to ADB server")
	}
	return &ADBConnection{conn: conn, timeout: timeout, host: host, port: port, ctx: ctx}, nil

}

func (c *ADBConnection) Close() error {
	return c.conn.Close()
}

func (c *ADBConnection) Read(p []byte) (n int, err error) {
	if c.timeout > 0 {
		c.conn.SetReadDeadline(time.Now().Add(c.timeout))
	}
	return c.conn.Read(p)
}

func (c *ADBConnection) Write(p []byte) error {
	if c.timeout > 0 {
		c.conn.SetWriteDeadline(time.Now().Add(c.timeout))
	}
	_, err := c.conn.Write(p)
	return err
}

func (c *ADBConnection) SetTimeout(timeout time.Duration) {
	c.timeout = timeout
}
