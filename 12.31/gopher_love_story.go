package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("=== Gopher 的爱情故事 ===")
	fmt.Println()

	time.Sleep(500 * time.Millisecond)

	scene1()
	time.Sleep(1 * time.Second)

	scene2()
	time.Sleep(1 * time.Second)

	scene3()

	fmt.Println()
	fmt.Println("🎉 复合成功！Gopher 学会了珍惜！")
}

func scene1() {
	fmt.Println("📸 第一张：Gopher 气鼓鼓叉腰")
	fmt.Println("   命令：rm -rf girlfriend")
	fmt.Println("   执行中...")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("   ✓ 删除成功（微信QQ已删除）")
	fmt.Println()
}

func scene2() {
	fmt.Println("📸 第二张：Gopher 蹲墙角抱头")
	fmt.Println("   命令：ls | grep girlfriend")
	fmt.Println("   执行中...")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("   → 无结果（后悔了，找不到女朋友了）")
	fmt.Println("   😭 十分钟后开始后悔...")
	fmt.Println()
}

func scene3() {
	fmt.Println("📸 第三张：Gopher 举着小花求和")
	fmt.Println("   命令：git revert 冲动操作")
	fmt.Println("   执行中...")
	time.Sleep(500 * time.Millisecond)
	fmt.Println("   → 复合成功（三小时后重新加回）")
	fmt.Println("   💕 爱意恢复完成！")
}
