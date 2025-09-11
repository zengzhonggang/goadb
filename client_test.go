package adb

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	if client.config.Host != "127.0.0.1" {
		t.Errorf("Expected host to be 127.0.0.1, got %s", client.config.Host)
	}

	if client.config.Port != 5037 {
		t.Errorf("Expected port to be 5037, got %d", client.config.Port)
	}
}

func TestGetDevicesList(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	devices, err := client.ListDevices(context.Background())
	if err != nil {
		t.Fatalf("Failed to get devices list: %v", err)
	}

	for _, device := range devices {
		t.Logf("Device: %s %s %s", device.Serial, device.Model, device.Status)
	}
}

func TestGetDevice(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	_, err = client.GetDevice(context.Background(), "127.0.0.1:5557")
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}
}

func TestDeviceClick(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	device, err := client.GetDevice(context.Background(), "127.0.0.1:5557")
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}
	err = device.Click(540, 830, context.Background(), 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to click: %v", err)
	}

	// 第二次点击，使用同一个设备实例
	err = device.Click(540, 830, context.Background(), 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to click: %v", err)
	}
}

func TestConnectionReuse(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// 第一次获取设备
	device1, err := client.GetDevice(context.Background(), "127.0.0.1:5557")
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}

	// 第二次获取同一个设备，应该返回同一个实例
	device2, err := client.GetDevice(context.Background(), "127.0.0.1:5557")
	if err != nil {
		t.Fatalf("Failed to get device: %v", err)
	}

	// 验证是同一个实例
	if device1 != device2 {
		t.Errorf("Expected same device instance, got different instances")
	}

	// 测试两个设备实例都能正常工作
	err = device1.Click(540, 830, context.Background(), 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to click with device1: %v", err)
	}

	err = device2.Click(540, 830, context.Background(), 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to click with device2: %v", err)
	}
}

// TestWaitForDevice 测试等待设备上线功能
func TestWaitForDevice(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// 测试等待已连接的设备
	devices, err := client.ListDevices(context.Background())
	if err != nil {
		t.Fatalf("Failed to list devices: %v", err)
	}

	if len(devices) > 0 {
		err = client.WaitForDevice(context.Background(), devices[0].Serial, 5*time.Second)
		if err != nil {
			t.Fatalf("Failed to wait for existing device: %v", err)
		}
		t.Logf("Successfully waited for device: %s", devices[0].Serial)
	} else {
		t.Skip("No devices connected, skipping WaitForDevice test")
	}
}

// TestConnectDevice 测试网络设备连接功能
func TestConnectDevice(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// 测试连接到本地设备（这通常会失败，但我们可以测试命令是否正确发送）
	err = client.ConnectDevice(context.Background(), "127.0.0.1", 5555)
	if err != nil {
		// 连接失败是正常的，因为可能没有设备在监听该端口
		t.Logf("Connect failed as expected: %v", err)
	} else {
		t.Logf("Successfully connected to 127.0.0.1:5555")
	}
}

// TestDisconnectDevice 测试设备断开功能
func TestDisconnectDevice(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// 测试断开不存在的设备连接
	err = client.DisconnectDevice(context.Background(), "127.0.0.1:5555")
	if err != nil {
		// 断开不存在的设备连接通常会失败，这是正常的
		t.Logf("Disconnect failed as expected: %v", err)
	} else {
		t.Logf("Successfully disconnected 127.0.0.1:5555")
	}
}

// TestGetDeviceWithRefresh 测试获取设备时的刷新功能
func TestGetDeviceWithRefresh(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// 测试获取不存在的设备，应该触发刷新逻辑
	_, err = client.GetDevice(context.Background(), "nonexistent-device")
	if err == nil {
		t.Error("Expected error when getting nonexistent device")
	} else {
		t.Logf("Expected error occurred: %v", err)
		// 验证错误消息包含预期的内容（可能是连接失败或设备未找到）
		if !strings.Contains(err.Error(), "not found after refresh") && !strings.Contains(err.Error(), "Failed to connect to ADB server") {
			t.Errorf("Expected error message to contain 'not found after refresh' or 'Failed to connect to ADB server', got: %s", err.Error())
		}
	}
}

func TestDevice_Swipe(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	devices, err := client.ListDevices(context.Background())
	if err != nil {
		t.Fatalf("Failed to list devices: %v", err)
	}
	device1, err := NewDevice(devices[0].Serial, client)
	if err != nil {
		t.Fatalf("Failed to create device1: %v", err)
	}
	err = device1.Swipe(1200, 600, 600, 600, context.Background(), 1000)
	if err != nil {
		t.Fatalf("Failed to swipe device1: %v", err)
	}
}

func TestDevice_Screenshot(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	devices, err := client.ListDevices(context.Background())
	if err != nil {
		t.Fatalf("Failed to list devices: %v", err)
	}
	if len(devices) == 0 {
		t.Fatalf("No devices connected")
	}

	device1, err := NewDevice(devices[0].Serial, client)
	if err != nil {
		t.Fatalf("Failed to create device1: %v", err)
	}

	screenshot, err := device1.Screenshot(context.Background(), 10*time.Second)
	if err != nil {
		t.Fatalf("Failed to take screenshot: %v", err)
	}

	// 把截图保存到测试目录
	outputPath := filepath.Join(os.TempDir(), "screenshot.png")
	file, err := os.Create(outputPath)
	if err != nil {
		t.Fatalf("Failed to create output file: %v", err)
	}
	defer file.Close()

	err = png.Encode(file, screenshot)
	if err != nil {
		t.Fatalf("Failed to encode screenshot: %v", err)
	}

	t.Logf("Screenshot saved to %s", outputPath)
}
