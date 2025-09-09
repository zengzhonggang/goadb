package adb

import (
	"context"
	"errors"
	"log"
	"strings"
	"time"
)

type ADBClientConfig struct {
	Host string
	Port int
}

// ADB Client
type ADBClient struct {
	config  *ADBClientConfig
	devices map[string]*Device
}

func NewClient() (*ADBClient, error) {
	config := &ADBClientConfig{
		Host: "127.0.0.1",
		Port: 5037,
	}
	client := &ADBClient{
		config:  config,
		devices: make(map[string]*Device),
	}
	return client, nil
}

func (c *ADBClient) generateADBConnection(ctx context.Context) (*ADBConnection, error) {
	conn, err := NewADBConnection(ctx, c.config.Host, c.config.Port, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return conn, nil
}

func (c *ADBClient) generateADBProtocol(conn *ADBConnection) *ADBProtocol {
	protocol := NewADBProtocol(conn, 5*time.Second)
	return protocol
}

func (c *ADBClient) ListDevices(ctx context.Context) ([]DeviceInfo, error) {
	conn, err := c.generateADBConnection(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	proto := c.generateADBProtocol(conn)
	output, err := proto.SendCommand(ctx, "host:devices-l", true)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return parseDeviceList(output), nil
}

func (c *ADBClient) GetDevice(ctx context.Context, serial string) (*Device, error) {
	if serial == "" {
		return nil, errors.New("Serial cannot be empty")
	}

	// 如果设备实例已经存在，直接返回复用
	if device, ok := c.devices[serial]; ok && device != nil {
		return device, nil
	}

	// 检查设备是否存在
	devices, _ := c.ListDevices(ctx)
	deviceExists := false
	for _, device := range devices {
		if device.Serial == serial {
			deviceExists = true
			break
		}
	}

	if !deviceExists {
		return nil, errors.New("Device not found")
	}

	// 创建设备实例（支持连接复用）
	deviceIns, err := NewDevice(serial, c)
	if err != nil {
		return nil, err
	}

	// 缓存设备实例
	c.devices[serial] = deviceIns
	return deviceIns, nil
}

func parseDeviceList(output string) []DeviceInfo {
	var devices []DeviceInfo
	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		device := DeviceInfo{
			Serial: parts[0],
			Status: parts[1],
		}
		// 解析额外信息
		for _, p := range parts[2:] {
			if strings.HasPrefix(p, "model:") {
				device.Model = strings.TrimPrefix(p, "model:")
			}
		}
		devices = append(devices, device)
	}
	return devices
}
