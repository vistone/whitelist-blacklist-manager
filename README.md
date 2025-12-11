# 黑白名单管理库 (Whitelist-Blacklist Manager)

[![Go Reference](https://pkg.go.dev/badge/github.com/vistone/whitelist-blacklist-manager.svg)](https://pkg.go.dev/github.com/vistone/whitelist-blacklist-manager)
[![License](https://img.shields.io/badge/license-BSD-blue.svg)](LICENSE)

一个通用的 Go 语言黑白名单管理库，支持在白名单和黑名单之间灵活切换。

## 功能特性

- ✅ **双向转换**: 支持从白名单移动到黑名单，也可以从黑名单恢复到白名单
- ✅ **自动互斥**: 添加到一个名单时，自动从另一个名单移除
- ✅ **内存存储**: 数据存储在内存中，高性能
- ✅ **线程安全**: 使用读写锁保证并发安全
- ✅ **详细信息**: 每个条目包含添加时间、更新时间和备注
- ✅ **灵活查询**: 支持查询状态、获取详细信息、列出所有条目

## 安装

```bash
go get github.com/vistone/whitelist-blacklist-manager
```

## 快速开始

```go
package main

import (
	"fmt"
	"github.com/vistone/whitelist-blacklist-manager/manager"
)

func main() {
	// 创建管理器（纯内存存储）
	m := manager.NewManager()
	
	// 添加到白名单
	m.AddToWhitelist("user1", "正常用户")
	
	// 添加到黑名单
	m.AddToBlacklist("user2", "违规用户")
	
	// 从白名单移动到黑名单
	m.MoveToBlacklist("user1", "发现违规")
	
	// 从黑名单恢复到白名单
	m.MoveToWhitelist("user2", "问题已解决")
	
	// 查询状态
	status := m.GetStatus("user1")
	fmt.Println(status) // 输出: blacklist
	
	// 检查是否在某个名单中
	if m.IsInWhitelist("user1") {
		fmt.Println("在白名单中")
	}
	
	if m.IsInBlacklist("user1") {
		fmt.Println("在黑名单中")
	}
}
```

## API 文档

完整的 API 文档请访问: https://pkg.go.dev/github.com/vistone/whitelist-blacklist-manager

### 创建管理器

```go
func NewManager() *Manager
```

创建一个新的管理器实例（纯内存存储）。

### 添加操作

```go
// 添加到白名单（如果已在黑名单，会自动移除）
func (m *Manager) AddToWhitelist(value string, note string)

// 添加到黑名单（如果已在白名单，会自动移除）
func (m *Manager) AddToBlacklist(value string, note string)
```

### 移除操作

```go
// 从白名单移除
func (m *Manager) RemoveFromWhitelist(value string)

// 从黑名单移除
func (m *Manager) RemoveFromBlacklist(value string)
```

### 移动操作

```go
// 从白名单移动到黑名单
func (m *Manager) MoveToBlacklist(value string, note string)

// 从黑名单移动到白名单
func (m *Manager) MoveToWhitelist(value string, note string)
```

### 查询操作

```go
// 获取状态
func (m *Manager) GetStatus(value string) Status
// 返回: StatusNone, StatusWhitelist, 或 StatusBlacklist

// 获取详细信息
func (m *Manager) GetEntry(value string) (*Entry, Status)

// 检查是否在白名单
func (m *Manager) IsInWhitelist(value string) bool

// 检查是否在黑名单
func (m *Manager) IsInBlacklist(value string) bool
```

### 列表操作

```go
// 获取所有白名单条目
func (m *Manager) GetAllWhitelist() map[string]*Entry

// 获取所有黑名单条目
func (m *Manager) GetAllBlacklist() map[string]*Entry

// 获取白名单数量
func (m *Manager) GetWhitelistCount() int

// 获取黑名单数量
func (m *Manager) GetBlacklistCount() int
```

### 清空操作

```go
// 清空白名单
func (m *Manager) ClearWhitelist()

// 清空黑名单
func (m *Manager) ClearBlacklist()

// 清空所有名单
func (m *Manager) ClearAll()
```

## 数据结构

### Entry

```go
type Entry struct {
    Value     string    // 值
    AddedAt   time.Time // 添加时间
    UpdatedAt time.Time // 更新时间
    Note      string    // 备注
}
```

### Status

```go
type Status int

const (
    StatusNone      Status = iota // 不在任何名单中
    StatusWhitelist               // 在白名单中
    StatusBlacklist               // 在黑名单中
)
```

## 使用场景

- 用户权限管理
- IP 地址过滤
- 域名管理
- 设备管理
- 任何需要在两个状态之间切换的场景

## 运行示例

```bash
go run example/main.go
```

## 运行测试

```bash
go test ./manager/...
```

或者运行测试并查看覆盖率：

```bash
go test -v -cover ./manager/...
```

## 注意事项

1. 管理器是线程安全的，可以在多个 goroutine 中并发使用
2. 数据存储在内存中，程序重启后数据会丢失
3. 移动操作会保留原始的添加时间，只更新更新时间
4. 添加操作如果值已存在，会更新备注和更新时间

## 贡献

欢迎提交 Issue 和 Pull Request！

## License

本项目采用 BSD 3-Clause License 开源协议。详情请查看 [LICENSE](LICENSE) 文件。

Copyright (c) 2025, vistone
