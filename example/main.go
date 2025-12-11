package main

import (
	"fmt"
	"github.com/vistone/whitelist-blacklist-manager/manager"
)

func main() {
	// 创建一个管理器（纯内存存储）
	m := manager.NewManager()

	fmt.Println("=== 黑白名单管理示例 ===")
	fmt.Println()

	// 1. 添加一些值到白名单
	fmt.Println("1. 添加值到白名单:")
	m.AddToWhitelist("user1", "正常用户")
	m.AddToWhitelist("user2", "VIP用户")
	m.AddToWhitelist("user3", "新用户")
	fmt.Printf("   白名单数量: %d\n", m.GetWhitelistCount())

	// 2. 查询状态
	fmt.Println("\n2. 查询状态:")
	status := m.GetStatus("user1")
	fmt.Printf("   user1 状态: %s\n", status)

	// 3. 从白名单移动到黑名单
	fmt.Println("\n3. 从白名单移动到黑名单:")
	m.MoveToBlacklist("user2", "违规操作")
	fmt.Printf("   user2 状态: %s\n", m.GetStatus("user2"))
	fmt.Printf("   白名单数量: %d, 黑名单数量: %d\n", m.GetWhitelistCount(), m.GetBlacklistCount())

	// 4. 从黑名单恢复到白名单
	fmt.Println("\n4. 从黑名单恢复到白名单:")
	m.MoveToWhitelist("user2", "问题已解决")
	fmt.Printf("   user2 状态: %s\n", m.GetStatus("user2"))
	fmt.Printf("   白名单数量: %d, 黑名单数量: %d\n", m.GetWhitelistCount(), m.GetBlacklistCount())

	// 5. 直接添加到黑名单
	fmt.Println("\n5. 直接添加到黑名单:")
	m.AddToBlacklist("user4", "恶意用户")
	fmt.Printf("   user4 状态: %s\n", m.GetStatus("user4"))

	// 6. 从黑名单恢复到白名单
	fmt.Println("\n6. 从黑名单恢复到白名单:")
	m.MoveToWhitelist("user4", "误判，已恢复")
	fmt.Printf("   user4 状态: %s\n", m.GetStatus("user4"))

	// 7. 获取详细信息
	fmt.Println("\n7. 获取详细信息:")
	entry, status := m.GetEntry("user1")
	if entry != nil {
		fmt.Printf("   user1: 状态=%s, 添加时间=%s, 更新时间=%s, 备注=%s\n",
			status, entry.AddedAt.Format("2006-01-02 15:04:05"),
			entry.UpdatedAt.Format("2006-01-02 15:04:05"), entry.Note)
	}

	// 8. 列出所有白名单
	fmt.Println("\n8. 所有白名单:")
	whitelist := m.GetAllWhitelist()
	for value, entry := range whitelist {
		fmt.Printf("   %s: %s\n", value, entry.Note)
	}

	// 9. 列出所有黑名单
	fmt.Println("\n9. 所有黑名单:")
	blacklist := m.GetAllBlacklist()
	if len(blacklist) == 0 {
		fmt.Println("   (空)")
	} else {
		for value, entry := range blacklist {
			fmt.Printf("   %s: %s\n", value, entry.Note)
		}
	}

	// 10. 测试来回切换
	fmt.Println("\n10. 测试来回切换:")
	testValue := "test_user"

	m.AddToWhitelist(testValue, "初始白名单")
	fmt.Printf("   添加到白名单后状态: %s\n", m.GetStatus(testValue))

	m.MoveToBlacklist(testValue, "移到黑名单")
	fmt.Printf("   移到黑名单后状态: %s\n", m.GetStatus(testValue))

	m.MoveToWhitelist(testValue, "恢复白名单")
	fmt.Printf("   恢复白名单后状态: %s\n", m.GetStatus(testValue))

	m.MoveToBlacklist(testValue, "再次移到黑名单")
	fmt.Printf("   再次移到黑名单后状态: %s\n", m.GetStatus(testValue))

	fmt.Println("\n=== 示例完成 ===")
	fmt.Println("数据存储在内存中")
}
