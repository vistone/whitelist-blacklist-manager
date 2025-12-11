// Package manager 提供了一个线程安全的黑白名单管理库。
// 支持在白名单和黑名单之间移动条目，具有自动互斥功能
// （添加到其中一个名单时，会自动从另一个名单中移除）。
package manager

import (
	"sync"
	"time"
)

// Manager 是一个线程安全的黑白名单条目管理器。
// 所有操作都可以在多个 goroutine 中并发安全使用。
type Manager struct {
	whitelist map[string]*Entry
	blacklist map[string]*Entry
	mu        sync.RWMutex
}

// Entry 表示白名单或黑名单中的单个条目。
// 包含值、时间戳和可选的备注。
type Entry struct {
	Value     string    // Value 是条目的值
	AddedAt   time.Time // AddedAt 是条目首次添加的时间
	UpdatedAt time.Time // UpdatedAt 是条目最后更新的时间
	Note      string    // Note 是条目的可选备注
}

// Status 表示值在名单中的状态。
type Status int

const (
	// StatusNone 表示值不在任何名单中
	StatusNone Status = iota
	// StatusWhitelist 表示值在白名单中
	StatusWhitelist
	// StatusBlacklist 表示值在黑名单中
	StatusBlacklist
)

// NewManager 创建并返回一个新的 Manager 实例。
// 管理器仅将数据存储在内存中，不会持久化到磁盘。
func NewManager() *Manager {
	return &Manager{
		whitelist: make(map[string]*Entry),
		blacklist: make(map[string]*Entry),
	}
}

// AddToWhitelist 将值添加到白名单。
// 如果值已在黑名单中，会先从黑名单中移除。
// 如果值已存在于白名单中，只会更新备注和 UpdatedAt。
func (m *Manager) AddToWhitelist(value string, note string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 如果已经在黑名单中，先从黑名单移除
	if _, exists := m.blacklist[value]; exists {
		delete(m.blacklist, value)
	}

	// 添加到白名单
	if entry, exists := m.whitelist[value]; exists {
		entry.UpdatedAt = now
		if note != "" {
			entry.Note = note
		}
	} else {
		m.whitelist[value] = &Entry{
			Value:     value,
			AddedAt:   now,
			UpdatedAt: now,
			Note:      note,
		}
	}
}

// AddToBlacklist 将值添加到黑名单。
// 如果值已在白名单中，会先从白名单中移除。
// 如果值已存在于黑名单中，只会更新备注和 UpdatedAt。
func (m *Manager) AddToBlacklist(value string, note string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 如果已经在白名单中，先从白名单移除
	if _, exists := m.whitelist[value]; exists {
		delete(m.whitelist, value)
	}

	// 添加到黑名单
	if entry, exists := m.blacklist[value]; exists {
		entry.UpdatedAt = now
		if note != "" {
			entry.Note = note
		}
	} else {
		m.blacklist[value] = &Entry{
			Value:     value,
			AddedAt:   now,
			UpdatedAt: now,
			Note:      note,
		}
	}
}

// RemoveFromWhitelist 从白名单中移除值。
// 如果值不在白名单中，此操作无效。
func (m *Manager) RemoveFromWhitelist(value string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.whitelist, value)
}

// RemoveFromBlacklist 从黑名单中移除值。
// 如果值不在黑名单中，此操作无效。
func (m *Manager) RemoveFromBlacklist(value string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.blacklist, value)
}

// MoveToBlacklist 将值从白名单移动到黑名单。
// 如果值原本在白名单中，会保留原始的 AddedAt 时间。
// 如果值原本不在白名单中，会使用当前时间添加到黑名单。
func (m *Manager) MoveToBlacklist(value string, note string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 从白名单移除
	entry, wasInWhitelist := m.whitelist[value]
	delete(m.whitelist, value)

	// 添加到黑名单
	if wasInWhitelist {
		// 保留原始添加时间，更新时间为现在
		m.blacklist[value] = &Entry{
			Value:     value,
			AddedAt:   entry.AddedAt,
			UpdatedAt: now,
			Note:      note,
		}
	} else {
		m.blacklist[value] = &Entry{
			Value:     value,
			AddedAt:   now,
			UpdatedAt: now,
			Note:      note,
		}
	}
}

// MoveToWhitelist 将值从黑名单移动到白名单。
// 如果值原本在黑名单中，会保留原始的 AddedAt 时间。
// 如果值原本不在黑名单中，会使用当前时间添加到白名单。
func (m *Manager) MoveToWhitelist(value string, note string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()

	// 从黑名单移除
	entry, wasInBlacklist := m.blacklist[value]
	delete(m.blacklist, value)

	// 添加到白名单
	if wasInBlacklist {
		// 保留原始添加时间，更新时间为现在
		m.whitelist[value] = &Entry{
			Value:     value,
			AddedAt:   entry.AddedAt,
			UpdatedAt: now,
			Note:      note,
		}
	} else {
		m.whitelist[value] = &Entry{
			Value:     value,
			AddedAt:   now,
			UpdatedAt: now,
			Note:      note,
		}
	}
}

// GetStatus 返回值的状态（StatusNone、StatusWhitelist 或 StatusBlacklist）。
func (m *Manager) GetStatus(value string) Status {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if _, exists := m.whitelist[value]; exists {
		return StatusWhitelist
	}
	if _, exists := m.blacklist[value]; exists {
		return StatusBlacklist
	}
	return StatusNone
}

// GetEntry 返回条目的详细信息及其状态。
// 如果未找到值，返回 (nil, StatusNone)。
func (m *Manager) GetEntry(value string) (*Entry, Status) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if entry, exists := m.whitelist[value]; exists {
		return entry, StatusWhitelist
	}
	if entry, exists := m.blacklist[value]; exists {
		return entry, StatusBlacklist
	}
	return nil, StatusNone
}

// IsInWhitelist 如果值在白名单中则返回 true。
func (m *Manager) IsInWhitelist(value string) bool {
	return m.GetStatus(value) == StatusWhitelist
}

// IsInBlacklist 如果值在黑名单中则返回 true。
func (m *Manager) IsInBlacklist(value string) bool {
	return m.GetStatus(value) == StatusBlacklist
}

// GetAllWhitelist 返回所有白名单条目的副本。
// 返回的 map 可以安全修改，不会影响内部状态。
func (m *Manager) GetAllWhitelist() map[string]*Entry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*Entry)
	for k, v := range m.whitelist {
		result[k] = v
	}
	return result
}

// GetAllBlacklist 返回所有黑名单条目的副本。
// 返回的 map 可以安全修改，不会影响内部状态。
func (m *Manager) GetAllBlacklist() map[string]*Entry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make(map[string]*Entry)
	for k, v := range m.blacklist {
		result[k] = v
	}
	return result
}

// GetWhitelistCount 返回白名单中的条目数量。
func (m *Manager) GetWhitelistCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.whitelist)
}

// GetBlacklistCount 返回黑名单中的条目数量。
func (m *Manager) GetBlacklistCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.blacklist)
}

// ClearWhitelist 清空白名单中的所有条目。
func (m *Manager) ClearWhitelist() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.whitelist = make(map[string]*Entry)
}

// ClearBlacklist 清空黑名单中的所有条目。
func (m *Manager) ClearBlacklist() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.blacklist = make(map[string]*Entry)
}

// ClearAll 清空白名单和黑名单中的所有条目。
func (m *Manager) ClearAll() {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.whitelist = make(map[string]*Entry)
	m.blacklist = make(map[string]*Entry)
}

// String 返回状态的字符串表示。
func (s Status) String() string {
	switch s {
	case StatusWhitelist:
		return "whitelist"
	case StatusBlacklist:
		return "blacklist"
	default:
		return "none"
	}
}
