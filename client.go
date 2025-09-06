package adb

import "context"

type ADBClientConfig struct {
	Host string
	Port int
}

// ADB Client
type ADBClient struct {
	config *ADBClientConfig
	conn   *ADBConnection
	proto  *ADBProtocol
}

func (c *ADBClient) Connect(ctx context.Context) error {

}

func (c *ADBClient) Disconnect(ctx context.Context) error {

}

func (c *ADBClient) ListDevices(ctx context.Context) ([]DeviceInfo, error) {

}

func (c *ADBClient) GetDevice(ctx context.Context, serial string) (Device, error) {

}

func (c *ADBClient) IsConnected(ctx context.Context) bool {
	return true
}
