package adb

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"time"
)

type DeviceInfo struct {
	Serial string
	Model  string
	Status string
}

type Device struct {
	Serial string
	client *ADBClient // 用于创建新连接的客户端引用
}

func NewDevice(serial string, client *ADBClient) (*Device, error) {
	d := &Device{
		Serial: serial,
		client: client,
	}
	return d, nil
}

func (d *Device) connectAndSelectDevice(ctx context.Context) (*ADBConnection, *ADBProtocol, error) {
	conn, err := d.client.generateADBConnection(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create ADB connection: %v", err)
	}

	proto := d.client.generateADBProtocol(conn)

	_, err = proto.SendCommand(ctx, "host:transport:"+d.Serial, false)
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("failed to select device transport '%s': %v", d.Serial, err)
	}

	proto.deviceSelected = true
	proto.selectedDevice = d.Serial

	return conn, proto, nil
}

// 点击屏幕
func (d *Device) Click(x, y int, ctx context.Context, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, proto, err := d.connectAndSelectDevice(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	shellCommand := fmt.Sprintf("shell:input tap %d %d", x, y)
	_, err = proto.SendShellCommand(ctx, d.Serial, shellCommand, false)
	if err != nil {
		return fmt.Errorf("failed to execute tap command: %v", err)
	}
	return nil
}

// 滑动屏幕
func (d *Device) Swipe(x1, y1, x2, y2 int, ctx context.Context, duration time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, duration+2*time.Second) // swipe 一般比 duration 稍长
	defer cancel()

	conn, proto, err := d.connectAndSelectDevice(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	shellCommand := fmt.Sprintf("shell:input swipe %d %d %d %d %d", x1, y1, x2, y2, duration.Milliseconds())
	_, err = proto.SendShellCommand(ctx, d.Serial, shellCommand, false)
	if err != nil {
		return fmt.Errorf("failed to execute swipe command: %v", err)
	}
	return nil
}

// 截图，返回 *image.RGBA
func (d *Device) Screenshot(ctx context.Context, timeout time.Duration) (*image.RGBA, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	conn, proto, err := d.connectAndSelectDevice(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	shellCommand := "shell:screencap -p"
	outStr, err := proto.SendShellCommand(ctx, d.Serial, shellCommand, true)
	if err != nil {
		return nil, fmt.Errorf("failed to capture screenshot: %v", err)
	}
	raw := []byte(outStr)

	pngSig := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	start := bytes.Index(raw, pngSig)
	if start == -1 {
		start = bytes.Index(raw, []byte{0x89, 'P', 'N', 'G'})
	}
	if start == -1 {
		peek := raw
		if len(peek) > 64 {
			peek = peek[:64]
		}
		return nil, fmt.Errorf("screenshot payload doesn't contain PNG header, first bytes: %x", peek)
	}

	pngData := raw[start:]

	img, err := png.Decode(bytes.NewReader(pngData))
	if err != nil {
		return nil, fmt.Errorf("failed to decode screenshot PNG: %w", err)
	}

	// 转成 *image.RGBA
	b := img.Bounds()
	rgba := image.NewRGBA(b)
	draw.Draw(rgba, b, img, b.Min, draw.Src)

	return rgba, nil
}
