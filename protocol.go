package adb

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"time"
)

type ADBProtocol struct {
	conn           *ADBConnection
	timeout        time.Duration
	deviceSelected bool   // 标记是否已选择设备
	selectedDevice string // 当前选择的设备
}

func NewADBProtocol(conn *ADBConnection, timeout time.Duration) *ADBProtocol {
	return &ADBProtocol{
		conn:           conn,
		timeout:        timeout,
		deviceSelected: false,
		selectedDevice: "",
	}
}

func (p *ADBProtocol) SendCommand(ctx context.Context, command string, readOutput bool) (string, error) {
	cmd := fmt.Sprintf("%04X%s", len(command), command)
	log.Println("Sending command:", cmd)
	if err := p.conn.Write([]byte(cmd)); err != nil {
		return "", err
	}

	// 先读取状态
	status, err := readStatus(ctx, p.timeout, p.conn)
	log.Println("Status:", status)
	if err != nil {
		return "", err
	}
	if status == "FAIL" {
		// 读取错误信息（一定带长度前缀）
		msg, _ := readMessage(ctx, p.timeout, p.conn)
		return "", fmt.Errorf("ADB FAIL: %s", msg)
	}
	if !readOutput {
		return "", nil
	}

	// 根据命令前缀选择读取方式
	if strings.HasPrefix(command, "host:") {
		// host 系列命令 → 返回数据带长度前缀
		data, err := readMessage(ctx, p.timeout, p.conn)
		log.Println("Received host data:", data)
		return data, err
	}

	if strings.HasPrefix(command, "shell:") {
		// shell 系列命令 → 输出是流式的，直到EOF
		data, err := readAll(ctx, p.timeout, p.conn)
		log.Println("Received shell output:", data)
		return data, err
	}

	// 其他命令，默认尝试带长度前缀
	data, err := readMessage(ctx, p.timeout, p.conn)
	log.Println("Received generic data:", data)
	return data, err
}

func (p *ADBProtocol) SendShellCommand(ctx context.Context, deviceId, command string, readOutput bool) (string, error) {
	cmd := fmt.Sprintf("%04X%s", len(command), command)
	log.Println("Sending shell command:", cmd)
	if err := p.conn.Write([]byte(cmd)); err != nil {
		return "", err
	}

	// 读取状态码
	status, err := readStatus(ctx, p.timeout, p.conn)
	if err != nil {
		return "", err
	}
	log.Println("Status after shell command:", status)

	if status == "FAIL" {
		msg, _ := readMessage(ctx, p.timeout, p.conn)
		return "", fmt.Errorf("ADB FAIL: %s", msg)
	}

	if !readOutput {
		return "", nil
	}

	// shell 输出是流式的
	output, err := readAll(ctx, p.timeout, p.conn)
	return output, err
}

// readMessage 读取 ADB 响应消息（带长度前缀）
func readMessage(ctx context.Context, timeout time.Duration, conn *ADBConnection) (string, error) {
	// 先读 4 字节长度
	lenBuf := make([]byte, 4)
	n, err := readOutputWithTimeout(conn, lenBuf, timeout, ctx)
	if err != nil {
		return "", err
	}
	if n != 4 {
		return "", fmt.Errorf("expected 4 bytes length prefix, got %d", n)
	}

	// 解析长度（十六进制字符串）
	var length int
	_, err = fmt.Sscanf(string(lenBuf), "%04X", &length)
	if err != nil {
		return "", fmt.Errorf("failed to parse length: %v", err)
	}

	// 读取指定长度的内容
	buf := make([]byte, length)
	n, err = readOutputWithTimeout(conn, buf, timeout, ctx)
	if err != nil {
		return "", err
	}
	if n != length {
		return "", fmt.Errorf("expected %d bytes, got %d", length, n)
	}

	return string(buf), nil
}

// 只读取状态（OKAY/FAIL）
func readStatus(ctx context.Context, timeout time.Duration, conn *ADBConnection) (string, error) {
	buf := make([]byte, 4)
	n, err := readOutputWithTimeout(conn, buf, timeout, ctx)
	if err != nil {
		return "", err
	}
	if n != 4 {
		return "", fmt.Errorf("expected 4 bytes for status, got %d", n)
	}
	return string(buf), nil
}

// 直接读到EOF为止
func readAll(ctx context.Context, timeout time.Duration, conn *ADBConnection) (string, error) {
	var output strings.Builder
	buf := make([]byte, 1024)

	for {
		n, err := readOutputWithTimeout(conn, buf, timeout, ctx)

		if n > 0 {
			output.Write(buf[:n])
		}

		if err != nil {
			if err == io.EOF {
				log.Println("readAll:", err)
				break
			}
			if err == context.DeadlineExceeded || err == context.Canceled {
				log.Printf("Read timed out or canceled: %v", err)
				return output.String(), err
			}
			return output.String(), err
		}

	}
	return output.String(), nil
}

func readOutputWithTimeout(conn *ADBConnection, buffer []byte, timeout time.Duration, ctx context.Context) (int, error) {
	conn.SetTimeout(timeout)
	done := make(chan struct {
		n   int
		err error
	}, 1)

	go func() {
		n, err := conn.Read(buffer)
		done <- struct {
			n   int
			err error
		}{n, err}
	}()

	select {
	case <-ctx.Done():
		log.Println("Timeout while receiving output")
		return 0, ctx.Err()
	case result := <-done:
		return result.n, result.err
	}
}
