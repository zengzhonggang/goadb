package adb

import (
	"context"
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
	config *ADBClientConfig
	conn   *ADBConnection
	proto  *ADBProtocol

	connected bool
}

func NewClient() (*ADBClient, error) {
	config := &ADBClientConfig{
		Host: "127.0.0.1",
		Port: 5037,
	}
	client := &ADBClient{
		config: config,
	}
	return client, nil
}
func (c *ADBClient) Connect(ctx context.Context) error {
	if c.connected {
		return nil
	}
	conn, err := NewADBConnection(ctx, c.config.Host, c.config.Port, 5*time.Second)
	if err != nil {
		log.Println("Failed to connect to ADB server")
		return err
	}
	c.conn = conn
	c.proto = NewADBProtocol(c.conn, 5*time.Second)
	// _, err = c.proto.SendCommand(ctx, "host:transport-all")
	_, err = c.proto.SendCommand(ctx, "host:devices")
	if err != nil {
		return err
	}
	c.connected = true
	return nil
}

func (c *ADBClient) Disconnect(ctx context.Context) error {
	if !c.connected {
		return nil
	}
	_, err := c.proto.SendCommand(ctx, "host:disconnect")
	if err != nil {
		return err
	}
	c.connected = false
	return c.conn.Close()

}

func (c *ADBClient) ListDevices(ctx context.Context) ([]DeviceInfo, error) {
	output, err := c.proto.SendCommand(ctx, "host:devices")
	if err != nil {
		log.Println(err)
		return nil, err
	}
	return parseDeviceList(output), nil

}

// func (c *ADBClient) GetDevice(ctx context.Context, serial string) (Device, error) {

// }

func (c *ADBClient) IsConnected(ctx context.Context) bool {
	return c.connected
}

func parseDeviceList(output string) []DeviceInfo {
	var devices []DeviceInfo
	for _, line := range strings.Split(output, "\n") {
		if line == "" {
			continue
		}
		device := DeviceInfo{}
		fields := strings.Fields(line)
		device.DeviceId = fields[0]
		device.Model = fields[1]
		device.Status = fields[2]
		devices = append(devices, device)
	}
	log.Printf("Found %d devices ", len(devices))
	log.Println(devices)
	return devices
}
