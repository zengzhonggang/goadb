# github-adb

一个轻量级的 Go 语言 ADB（Android Debug Bridge）客户端库，用于与 Android 设备进行通信和控制。

## 特性

- 🚀 **轻量级设计** - 基于 Go 标准库，零外部依赖
- 📱 **设备管理** - 支持设备列表获取、连接管理和状态检测
- 🎯 **触控操作** - 支持屏幕点击、滑动等基本操作
- 📸 **屏幕截图** - 获取设备屏幕截图功能
- ⏱️ **超时控制** - 完善的 Context 超时和取消机制
- 🔄 **连接复用** - 智能的设备连接缓存和复用

## 快速开始

### 前置条件

1. 确保已安装 Android SDK 或 ADB 工具
2. 启动 ADB 服务：`adb start-server`
3. 连接 Android 设备并开启 USB 调试

### 安装

```bash
go get github.com/zengzhonggang/goadb
```

### 基本使用

```go
package main

import (
    "context"
    "fmt"
    "log"
    "strings"
    "time"

    "github.com/zengzhonggang/goadb"
)

func main() {
    // 创建 ADB 客户端
    client, err := adb.NewClient()
    if err != nil {
        log.Fatalf("创建 ADB 客户端失败: %v", err)
    }

    // 设置超时上下文
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()

    deviceSerial := "127.0.0.1:5555" // 目标设备序列号

    // 智能设备获取 - 包含自动连接功能
    device, err := getOrConnectDevice(client, ctx, deviceSerial)
    if err != nil {
        log.Fatalf("无法获取或连接到设备: %v", err)
    }

    fmt.Printf("成功连接到设备: %s\n", device.Serial)

    // 执行设备操作
    err = device.Click(540, 830, ctx, 5*time.Second)
    if err != nil {
        log.Fatalf("点击操作失败: %v", err)
    }

    fmt.Println("点击操作执行成功！")
}

// getOrConnectDevice 智能获取设备，如果设备不存在则尝试连接
func getOrConnectDevice(client *adb.ADBClient, ctx context.Context, serial string) (*adb.Device, error) {
    // 首先尝试直接获取设备（内置了自动刷新功能）
    device, err := client.GetDevice(ctx, serial)
    if err == nil {
        return device, nil
    }

    fmt.Printf("设备 %s 未找到，尝试连接...\n", serial)

    // 如果是网络设备格式（包含:），尝试网络连接
    if strings.Contains(serial, ":") {
        parts := strings.Split(serial, ":")
        if len(parts) == 2 {
            host := parts[0]
            port := 5555 // 默认端口
            if parts[1] != "" {
                // 这里可以解析端口号，简化示例使用默认值
            }

            // 尝试连接网络设备
            fmt.Printf("尝试连接网络设备 %s:%d...\n", host, port)
            err = client.ConnectDevice(ctx, host, port)
            if err != nil {
                return nil, fmt.Errorf("连接网络设备失败: %v", err)
            }

            // 等待设备上线
            fmt.Println("等待设备上线...")
            err = client.WaitForDevice(ctx, serial, 10*time.Second)
            if err != nil {
                return nil, fmt.Errorf("等待设备上线失败: %v", err)
            }

            // 再次尝试获取设备
            device, err = client.GetDevice(ctx, serial)
            if err != nil {
                return nil, fmt.Errorf("连接后仍无法获取设备: %v", err)
            }

            fmt.Printf("成功连接网络设备: %s\n", serial)
            return device, nil
        }
    }

    // 对于 USB 设备，等待设备插入
    fmt.Printf("等待 USB 设备 %s 连接...\n", serial)
    err = client.WaitForDevice(ctx, serial, 30*time.Second)
    if err != nil {
        return nil, fmt.Errorf("等待 USB 设备失败: %v。请检查设备是否已连接并开启 USB 调试", err)
    }

    // 再次尝试获取设备
    device, err = client.GetDevice(ctx, serial)
    if err != nil {
        return nil, fmt.Errorf("设备上线后仍无法获取: %v", err)
    }

    return device, nil
}
```

### 简化使用示例

如果你只需要基本功能，可以使用更简单的方式：

```go
package main

import (
    "context"
    "fmt"
    "log"
    "time"

    "github.com/zengzhonggang/goadb"
)

func main() {
    // 创建 ADB 客户端
    client, err := adb.NewClient()
    // 可以指定host和port参数
    // client, err := adb.NewClient(adb.ClientWithHost("192.168.1.100"), adb.ClientWithPort(5555))
    if err != nil {
        log.Fatalf("创建 ADB 客户端失败: %v", err)
    }

    // 设置超时上下文
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // 获取设备列表
    devices, err := client.ListDevices(ctx)
    if err != nil {
        log.Fatalf("获取设备列表失败: %v", err)
    }

    fmt.Println("已连接设备:")
    for _, device := range devices {
        fmt.Printf("序列号: %s, 型号: %s, 状态: %s\n",
            device.Serial, device.Model, device.Status)
    }

    if len(devices) == 0 {
        log.Fatal("未检测到任何连接的设备")
    }

    // 获取第一个设备（内置自动刷新功能）
    device, err := client.GetDevice(ctx, devices[0].Serial)
    if err != nil {
        log.Fatalf("获取设备实例失败: %v", err)
    }

    // 执行点击操作
    err = device.Click(540, 830, ctx, 5*time.Second)
    if err != nil {
        log.Fatalf("点击操作失败: %v", err)
    }

    fmt.Println("点击操作执行成功！")
}
```

## API 参考

### ADBClient

#### 创建客户端

```go
client, err := adb.NewClient()
```

创建一个默认配置的 ADB 客户端，连接到本地 ADB 服务器（127.0.0.1:5037）。

#### 获取设备列表

```go
devices, err := client.ListDevices(ctx)
```

返回所有已连接设备的信息列表。

#### 获取设备实例

```go
device, err := client.GetDevice(ctx, serial)
```

根据设备序列号获取设备操作实例。支持设备实例缓存和复用。

**新功能**：如果设备不存在，会自动尝试刷新设备列表并重新搜索设备。

#### 等待设备上线

```go
err := client.WaitForDevice(ctx, serial, maxWait)
```

等待指定设备上线，适用于自动化脚本中等待设备准备就绪的场景。

**参数：**

- `ctx` - 上下文，用于取消操作
- `serial` - 设备序列号
- `maxWait` - 最大等待时间

#### 连接网络设备

```go
err := client.ConnectDevice(ctx, host, port)
```

连接网络设备，类似 `adb connect` 命令。

**参数：**

- `ctx` - 上下文
- `host` - 设备 IP 地址
- `port` - 端口号（通常是 5555）

**注意**：网络设备连接需要先通过 USB 启用网络调试：

```bash
adb tcpip 5555
```

#### 断开设备连接

```go
err := client.DisconnectDevice(ctx, serial)
```

断开指定设备的连接，类似 `adb disconnect` 命令。

### Device

#### 屏幕点击

```go
err := device.Click(x, y, ctx, timeout)
```

在指定坐标执行点击操作。

**参数：**

- `x, y` - 屏幕坐标
- `ctx` - 上下文，用于取消操作
- `timeout` - 操作超时时间

#### 屏幕滑动

```go
err := device.Swipe(x1, y1, x2, y2, ctx, duration)
```

从起始坐标滑动到结束坐标。

**参数：**

- `x1, y1` - 起始坐标
- `x2, y2` - 结束坐标
- `ctx` - 上下文
- `duration` - 滑动持续时间

#### 截图

```go
img, err := device.Screenshot(ctx, timeout)
```

获取设备当前屏幕截图，返回 `*image.RGBA` 格式图像。

### 数据结构

#### DeviceInfo

```go
type DeviceInfo struct {
    Serial string // 设备序列号
    Model  string // 设备型号
    Status string // 设备状态
}
```

## 高级用法

### 自定义超时控制

```go
// 为每个操作设置不同的超时时间
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 点击操作使用较短超时
err := device.Click(100, 200, ctx, 3*time.Second)

// 截图操作使用较长超时
img, err := device.Screenshot(ctx, 10*time.Second)
```

### 错误处理

```go
devices, err := client.ListDevices(ctx)
if err != nil {
    switch {
    case strings.Contains(err.Error(), "connection refused"):
        log.Println("ADB 服务器未启动，请运行 'adb start-server'")
    case strings.Contains(err.Error(), "timeout"):
        log.Println("操作超时，请检查设备连接")
    default:
        log.Printf("未知错误: %v", err)
    }
    return
}
```

### 设备连接和管理

```go
// 等待设备上线
err := client.WaitForDevice(ctx, "127.0.0.1:5555", 30*time.Second)
if err != nil {
    log.Printf("等待设备超时: %v", err)
    return
}

// 连接网络设备
err = client.ConnectDevice(ctx, "192.168.1.100", 5555)
if err != nil {
    log.Printf("连接网络设备失败: %v", err)
} else {
    log.Println("成功连接网络设备")
}

// 获取设备（包含自动刷新功能）
device, err := client.GetDevice(ctx, "127.0.0.1:5555")
if err != nil {
    log.Printf("获取设备失败: %v", err)
    return
}

// 使用完毕后断开连接
defer func() {
    err := client.DisconnectDevice(ctx, "127.0.0.1:5555")
    if err != nil {
        log.Printf("断开设备连接失败: %v", err)
    }
}()
```

## 架构设计

项目采用分层架构设计：

```text
应用层    │ 用户代码
─────────┼─────────────
库层      │ ADBClient → Device
─────────┼─────────────
协议层    │ ADBProtocol
─────────┼─────────────
连接层    │ ADBConnection
─────────┼─────────────
网络层    │ TCP/ADB Server
```

### 核心组件

- **ADBClient** - 客户端管理器，负责设备发现和连接管理
- **Device** - 设备操作封装，提供高级设备控制接口
- **ADBProtocol** - ADB 协议实现，处理命令发送和响应解析
- **ADBConnection** - 网络连接管理，封装 TCP 连接和超时控制

## 常见问题

### 1. 连接失败

**问题**：`Failed to connect to ADB server`

**解决方案**：

```bash
# 启动 ADB 服务器
adb start-server

# 检查 ADB 服务状态
adb devices
```

### 2. 设备未找到

**问题**：`Device not found` 或 `device 'xxx' not found after refresh`

**解决方案**：

- 确保设备已连接并开启 USB 调试
- 检查设备是否已授权：`adb devices`
- 重新连接设备或重启 ADB 服务
- 使用 `WaitForDevice` 方法等待设备上线

```go
// 等待设备上线
err := client.WaitForDevice(ctx, serial, 30*time.Second)
if err != nil {
    log.Printf("设备未上线: %v", err)
}
```

### 3. 网络设备连接问题

**问题**：网络设备连接失败

**解决方案**：

1. 确保设备和电脑在同一网络
2. 先通过 USB 启用网络调试：

```bash
adb tcpip 5555
```

3. 再使用网络连接：

```go
err := client.ConnectDevice(ctx, "192.168.1.100", 5555)
```

### 4. 操作超时

**问题**：点击或截图操作超时

**解决方案**：

- 增加超时时间
- 检查设备响应速度
- 确保设备未锁屏或处于休眠状态

```go
// 使用更长的超时时间
ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 点击操作使用较短超时
err := device.Click(100, 200, ctx, 10*time.Second)

// 截图操作使用较长超时
img, err := device.Screenshot(ctx, 15*time.Second)
```

### 5. 截图失败

**问题**：截图返回空数据或解析失败

**解决方案**：

- 确保设备支持 `screencap -p` 命令
- 检查设备权限设置
- 尝试更长的超时时间

## 性能优化

### 连接复用

库内置了设备连接缓存机制，同一设备的多次操作会复用连接实例：

```go
// 第一次调用会创建连接
device1, _ := client.GetDevice(ctx, serial)

// 第二次调用会复用缓存的连接
device2, _ := client.GetDevice(ctx, serial) // device1 == device2
```

### 并发控制

虽然支持连接复用，但建议避免同时在多个 goroutine 中操作同一设备：

```go
// 推荐：顺序操作
device.Click(100, 200, ctx, timeout)
device.Swipe(100, 200, 300, 400, ctx, duration)

// 避免：并发操作同一设备
// go device.Click(...)
// go device.Swipe(...) // 可能导致冲突
```

## 许可证

本项目采用 MIT 许可证。详见 [LICENSE](LICENSE) 文件。
