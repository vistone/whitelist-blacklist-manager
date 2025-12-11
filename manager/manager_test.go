package manager

import (
	"testing"
	"time"
)

func TestNewManager(t *testing.T) {
	m := NewManager()
	if m == nil {
		t.Fatal("NewManager() returned nil")
	}
	if m.GetWhitelistCount() != 0 {
		t.Errorf("Expected whitelist count 0, got %d", m.GetWhitelistCount())
	}
	if m.GetBlacklistCount() != 0 {
		t.Errorf("Expected blacklist count 0, got %d", m.GetBlacklistCount())
	}
}

func TestAddToWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "test note")

	if !m.IsInWhitelist("user1") {
		t.Error("user1 should be in whitelist")
	}
	if m.IsInBlacklist("user1") {
		t.Error("user1 should not be in blacklist")
	}
	if m.GetWhitelistCount() != 1 {
		t.Errorf("Expected whitelist count 1, got %d", m.GetWhitelistCount())
	}

	entry, status := m.GetEntry("user1")
	if entry == nil {
		t.Fatal("Entry should not be nil")
	}
	if status != StatusWhitelist {
		t.Errorf("Expected status StatusWhitelist, got %v", status)
	}
	if entry.Value != "user1" {
		t.Errorf("Expected value 'user1', got '%s'", entry.Value)
	}
	if entry.Note != "test note" {
		t.Errorf("Expected note 'test note', got '%s'", entry.Note)
	}
}

func TestAddToBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "test note")

	if m.IsInWhitelist("user1") {
		t.Error("user1 should not be in whitelist")
	}
	if !m.IsInBlacklist("user1") {
		t.Error("user1 should be in blacklist")
	}
	if m.GetBlacklistCount() != 1 {
		t.Errorf("Expected blacklist count 1, got %d", m.GetBlacklistCount())
	}
}

func TestAddToWhitelistRemovesFromBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "blacklisted")
	m.AddToWhitelist("user1", "whitelisted")

	if m.IsInBlacklist("user1") {
		t.Error("user1 should not be in blacklist after adding to whitelist")
	}
	if !m.IsInWhitelist("user1") {
		t.Error("user1 should be in whitelist")
	}
	if m.GetBlacklistCount() != 0 {
		t.Errorf("Expected blacklist count 0, got %d", m.GetBlacklistCount())
	}
}

func TestAddToBlacklistRemovesFromWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "whitelisted")
	m.AddToBlacklist("user1", "blacklisted")

	if m.IsInWhitelist("user1") {
		t.Error("user1 should not be in whitelist after adding to blacklist")
	}
	if !m.IsInBlacklist("user1") {
		t.Error("user1 should be in blacklist")
	}
	if m.GetWhitelistCount() != 0 {
		t.Errorf("Expected whitelist count 0, got %d", m.GetWhitelistCount())
	}
}

func TestMoveToBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "initial")
	entry1, _ := m.GetEntry("user1")
	originalAddedAt := entry1.AddedAt

	time.Sleep(10 * time.Millisecond) // 确保时间不同
	m.MoveToBlacklist("user1", "moved")

	if m.IsInWhitelist("user1") {
		t.Error("user1 should not be in whitelist")
	}
	if !m.IsInBlacklist("user1") {
		t.Error("user1 should be in blacklist")
	}

	entry2, status := m.GetEntry("user1")
	if entry2 == nil {
		t.Fatal("Entry should not be nil")
	}
	if status != StatusBlacklist {
		t.Errorf("Expected status StatusBlacklist, got %v", status)
	}
	if !entry2.AddedAt.Equal(originalAddedAt) {
		t.Error("AddedAt should be preserved when moving")
	}
	if entry2.UpdatedAt.Before(originalAddedAt) {
		t.Error("UpdatedAt should be updated")
	}
	if entry2.Note != "moved" {
		t.Errorf("Expected note 'moved', got '%s'", entry2.Note)
	}
}

func TestMoveToWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "initial")
	entry1, _ := m.GetEntry("user1")
	originalAddedAt := entry1.AddedAt

	time.Sleep(10 * time.Millisecond)
	m.MoveToWhitelist("user1", "moved")

	if m.IsInBlacklist("user1") {
		t.Error("user1 should not be in blacklist")
	}
	if !m.IsInWhitelist("user1") {
		t.Error("user1 should be in whitelist")
	}

	entry2, status := m.GetEntry("user1")
	if entry2 == nil {
		t.Fatal("Entry should not be nil")
	}
	if status != StatusWhitelist {
		t.Errorf("Expected status StatusWhitelist, got %v", status)
	}
	if !entry2.AddedAt.Equal(originalAddedAt) {
		t.Error("AddedAt should be preserved when moving")
	}
}

func TestRemoveFromWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "test")
	m.RemoveFromWhitelist("user1")

	if m.IsInWhitelist("user1") {
		t.Error("user1 should not be in whitelist after removal")
	}
	if m.GetStatus("user1") != StatusNone {
		t.Errorf("Expected status StatusNone, got %v", m.GetStatus("user1"))
	}
}

func TestRemoveFromBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "test")
	m.RemoveFromBlacklist("user1")

	if m.IsInBlacklist("user1") {
		t.Error("user1 should not be in blacklist after removal")
	}
	if m.GetStatus("user1") != StatusNone {
		t.Errorf("Expected status StatusNone, got %v", m.GetStatus("user1"))
	}
}

func TestGetStatus(t *testing.T) {
	m := NewManager()

	if m.GetStatus("nonexistent") != StatusNone {
		t.Error("Nonexistent value should return StatusNone")
	}

	m.AddToWhitelist("user1", "")
	if m.GetStatus("user1") != StatusWhitelist {
		t.Error("user1 should return StatusWhitelist")
	}

	m.AddToBlacklist("user2", "")
	if m.GetStatus("user2") != StatusBlacklist {
		t.Error("user2 should return StatusBlacklist")
	}
}

func TestGetAllWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "note1")
	m.AddToWhitelist("user2", "note2")

	whitelist := m.GetAllWhitelist()
	if len(whitelist) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(whitelist))
	}

	if whitelist["user1"] == nil {
		t.Error("user1 should be in whitelist")
	}
	if whitelist["user2"] == nil {
		t.Error("user2 should be in whitelist")
	}
}

func TestGetAllBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "note1")
	m.AddToBlacklist("user2", "note2")

	blacklist := m.GetAllBlacklist()
	if len(blacklist) != 2 {
		t.Errorf("Expected 2 entries, got %d", len(blacklist))
	}
}

func TestClearWhitelist(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "")
	m.AddToWhitelist("user2", "")
	m.ClearWhitelist()

	if m.GetWhitelistCount() != 0 {
		t.Errorf("Expected whitelist count 0, got %d", m.GetWhitelistCount())
	}
}

func TestClearBlacklist(t *testing.T) {
	m := NewManager()

	m.AddToBlacklist("user1", "")
	m.AddToBlacklist("user2", "")
	m.ClearBlacklist()

	if m.GetBlacklistCount() != 0 {
		t.Errorf("Expected blacklist count 0, got %d", m.GetBlacklistCount())
	}
}

func TestClearAll(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "")
	m.AddToBlacklist("user2", "")
	m.ClearAll()

	if m.GetWhitelistCount() != 0 {
		t.Errorf("Expected whitelist count 0, got %d", m.GetWhitelistCount())
	}
	if m.GetBlacklistCount() != 0 {
		t.Errorf("Expected blacklist count 0, got %d", m.GetBlacklistCount())
	}
}

func TestStatusString(t *testing.T) {
	if StatusNone.String() != "none" {
		t.Errorf("Expected 'none', got '%s'", StatusNone.String())
	}
	if StatusWhitelist.String() != "whitelist" {
		t.Errorf("Expected 'whitelist', got '%s'", StatusWhitelist.String())
	}
	if StatusBlacklist.String() != "blacklist" {
		t.Errorf("Expected 'blacklist', got '%s'", StatusBlacklist.String())
	}
}

func TestConcurrentAccess(t *testing.T) {
	m := NewManager()
	done := make(chan bool)

	// 并发添加
	for i := 0; i < 100; i++ {
		go func(n int) {
			m.AddToWhitelist("user", "")
			done <- true
		}(i)
	}

	// 等待所有goroutine完成
	for i := 0; i < 100; i++ {
		<-done
	}

	// 应该只有一个条目（因为key相同）
	if m.GetWhitelistCount() != 1 {
		t.Errorf("Expected whitelist count 1, got %d", m.GetWhitelistCount())
	}
}

func TestUpdateExistingEntry(t *testing.T) {
	m := NewManager()

	m.AddToWhitelist("user1", "note1")
	entry1, _ := m.GetEntry("user1")
	originalAddedAt := entry1.AddedAt

	time.Sleep(10 * time.Millisecond)
	m.AddToWhitelist("user1", "note2")

	entry2, _ := m.GetEntry("user1")
	if !entry2.AddedAt.Equal(originalAddedAt) {
		t.Error("AddedAt should not change when updating existing entry")
	}
	if entry2.UpdatedAt.Before(originalAddedAt) {
		t.Error("UpdatedAt should be updated")
	}
	if entry2.Note != "note2" {
		t.Errorf("Expected note 'note2', got '%s'", entry2.Note)
	}
}
