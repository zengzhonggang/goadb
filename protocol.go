package adb

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"
)

type ADBProtocol struct {
	conn    *ADBConnection
	timeout time.Duration
}

func NewADBProtocol(conn *ADBConnection, timeout time.Duration) *ADBProtocol {
	return &ADBProtocol{conn: conn, timeout: timeout}
}

// SendCommand 发送命令并返回结果
func (p *ADBProtocol) SendCommand(ctx context.Context, command string) (string, error) {
	cmd := fmt.Sprintf("%04X%s", len(command), command)
	log.Println("Sending command:", cmd)
	if err := p.conn.Write([]byte(cmd)); err != nil {
		return "", err
	}

	// 先读取状态
	status, err := p.readStatus(ctx)
	if err != nil {
		return "", err
	}
	if status == "FAIL" {
		// 读取错误信息
		msg, _ := p.readData(ctx)
		return "", fmt.Errorf("ADB FAIL: %s", msg)
	}

	// 有些命令只返回 OKAY，没有数据
	data, _ := p.readData(ctx)
	log.Println("Received data:", data)
	return data, nil
}

// SendShellCommand 发送 shell 命令（需要先选择设备）
func (p *ADBProtocol) SendShellCommand(ctx context.Context, deviceId, command string) (string, error) {
	if deviceId != "" {
		cmd := fmt.Sprintf("host:transport:%s", deviceId)
		if _, err := p.SendCommand(ctx, cmd); err != nil {
			return "", fmt.Errorf("failed to connect to device %s: %w", deviceId, err)
		}
	}

	// shell:xxx 命令
	return p.SendCommand(ctx, command)
}

// 读取状态：OKAY 或 FAIL
func (p *ADBProtocol) readStatus(ctx context.Context) (string, error) {
	buf := make([]byte, 4)
	if _, err := p.receiveOutputWithTimeout(ctx, buf, p.timeout); err != nil {
		return "", err
	}
	return string(buf), nil
}

// 读取后续数据（如果有）
func (p *ADBProtocol) readData(ctx context.Context) (string, error) {
	lenBuf := make([]byte, 4)
	if _, err := p.receiveOutputWithTimeout(ctx, lenBuf, p.timeout); err != nil {
		// 说明没有更多数据，直接返回空
		return "", nil
	}

	length, err := strconv.ParseInt(string(lenBuf), 16, 32)
	if err != nil {
		// 不是合法长度，说明没有数据
		return "", nil
	}

	buf := make([]byte, length)
	if _, err := p.receiveOutputWithTimeout(ctx, buf, p.timeout); err != nil {
		return "", err
	}
	return string(buf), nil
}

func (p *ADBProtocol) receiveOutputWithTimeout(ctx context.Context, buffer []byte, timeout time.Duration) (int, error) {
	p.conn.SetTimeout(timeout)

	done := make(chan struct {
		n   int
		err error
	}, 1)

	go func() {
		n, err := p.conn.Read(buffer)
		done <- struct {
			n   int
			err error
		}{n, err}
	}()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case result := <-done:
		return result.n, result.err
	}
}
