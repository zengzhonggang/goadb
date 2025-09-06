package adb

import (
	"net"
	"time"
)

type ADBConnection struct {
	conn    net.Conn      // 网络连接
	timeout time.Duration // 超时时间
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
