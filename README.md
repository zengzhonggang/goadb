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

    // 获取第一个设备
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

### 设备连接检测

```go
func waitForDevice(client *adb.ADBClient, serial string, maxWait time.Duration) error {
    ctx, cancel := context.WithTimeout(context.Background(), maxWait)
    defer cancel()

    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return fmt.Errorf("等待设备超时")
        case <-ticker.C:
            devices, err := client.ListDevices(ctx)
            if err != nil {
                continue
            }
            for _, device := range devices {
                if device.Serial == serial && device.Status == "device" {
                    return nil
                }
            }
        }
    }
}
```

## 架构设计

项目采用分层架构设计：

```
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

**问题**：`Device not found`

**解决方案**：

- 确保设备已连接并开启 USB 调试
- 检查设备是否已授权：`adb devices`
- 重新连接设备或重启 ADB 服务

### 3. 操作超时

**问题**：点击或截图操作超时

**解决方案**：

- 增加超时时间
- 检查设备响应速度
- 确保设备未锁屏或处于休眠状态

### 4. 截图失败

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
