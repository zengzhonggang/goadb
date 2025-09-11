package adb

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
)

type ADBClientConfig struct {
	Host string
	Port int
}

type ADBClientOption func(*ADBClientConfig)

// ADB Client
type ADBClient struct {
	config  *ADBClientConfig
	devices map[string]*Device
}

func ClientWithHost(host string) ADBClientOption {
	return func(config *ADBClientConfig) {
		config.Host = host
	}
}
func ClientWithPort(port int) ADBClientOption {
	return func(config *ADBClientConfig) {
		config.Port = port
	}
}

func NewClient(options ...ADBClientOption) (*ADBClient, error) {
	config := &ADBClientConfig{
		Host: "127.0.0.1",
		Port: 5037,
	}
	for _, option := range options {
		option(config)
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
		// 设备不存在时，尝试让adb服务器重新搜索设备
		log.Printf("Device %s not found, attempting to refresh device list", serial)

		// 发送 host:devices 命令刷新设备列表
		err := c.refreshDeviceList(ctx)
		if err != nil {
			log.Printf("Failed to refresh device list: %v", err)
		}

		// 再次检查设备是否存在
		devices, err = c.ListDevices(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list devices after refresh: %v", err)
		}

		for _, device := range devices {
			if device.Serial == serial {
				deviceExists = true
				break
			}
		}

		if !deviceExists {
			return nil, fmt.Errorf("device '%s' not found after refresh. Make sure the device is connected and USB debugging is enabled", serial)
		}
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

// refreshDeviceList 刷新设备列表，让adb服务器重新扫描设备
func (c *ADBClient) refreshDeviceList(ctx context.Context) error {
	conn, err := c.generateADBConnection(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	proto := c.generateADBProtocol(conn)
	// 发送 host:devices 命令触发设备扫描
	_, err = proto.SendCommand(ctx, "host:devices", false)
	if err != nil {
		log.Printf("Failed to refresh device list: %v", err)
		return err
	}

	log.Println("Device list refreshed")
	return nil
}

// WaitForDevice 等待指定设备上线
func (c *ADBClient) WaitForDevice(ctx context.Context, serial string, maxWait time.Duration) error {
	if serial == "" {
		return errors.New("Serial cannot be empty")
	}

	ctx, cancel := context.WithTimeout(ctx, maxWait)
	defer cancel()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	log.Printf("Waiting for device %s to come online...", serial)

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("timeout waiting for device '%s' to come online", serial)
		case <-ticker.C:
			devices, err := c.ListDevices(ctx)
			if err != nil {
				log.Printf("Failed to list devices while waiting: %v", err)
				continue
			}

			for _, device := range devices {
				if device.Serial == serial && device.Status == "device" {
					log.Printf("Device %s is now online", serial)
					return nil
				}
			}
		}
	}
}

// ConnectDevice 连接网络设备，类似 adb connect 命令
func (c *ADBClient) ConnectDevice(ctx context.Context, host string, port int) error {
	if host == "" {
		return errors.New("Host cannot be empty")
	}
	if port <= 0 {
		return errors.New("Port must be positive")
	}

	conn, err := c.generateADBConnection(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	proto := c.generateADBProtocol(conn)
	connectCmd := fmt.Sprintf("host:connect:%s:%d", host, port)

	log.Printf("Connecting to device at %s:%d", host, port)

	output, err := proto.SendCommand(ctx, connectCmd, true)
	if err != nil {
		return fmt.Errorf("failed to connect to device %s:%d: %v", host, port, err)
	}

	log.Printf("Connect result: %s", output)

	// 检查连接结果
	if strings.Contains(output, "connected") {
		log.Printf("Successfully connected to %s:%d", host, port)
		return nil
	} else if strings.Contains(output, "already connected") {
		log.Printf("Device %s:%d is already connected", host, port)
		return nil
	} else {
		return fmt.Errorf("failed to connect to device %s:%d: %s", host, port, output)
	}
}

// DisconnectDevice 断开设备连接，类似 adb disconnect 命令
func (c *ADBClient) DisconnectDevice(ctx context.Context, serial string) error {
	if serial == "" {
		return errors.New("Serial cannot be empty")
	}

	conn, err := c.generateADBConnection(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	proto := c.generateADBProtocol(conn)
	disconnectCmd := fmt.Sprintf("host:disconnect:%s", serial)

	log.Printf("Disconnecting device %s", serial)

	output, err := proto.SendCommand(ctx, disconnectCmd, true)
	if err != nil {
		return fmt.Errorf("failed to disconnect device %s: %v", serial, err)
	}

	log.Printf("Disconnect result: %s", output)

	// 从缓存中移除设备实例
	delete(c.devices, serial)

	return nil
}
