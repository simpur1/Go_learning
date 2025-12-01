package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

/*
==================== Go 字符串和rune完全指南 ====================

核心概念：
1. 字符串（string）：不可变的字节序列
2. byte：uint8的别名，表示一个字节
3. rune：int32的别名，表示一个Unicode码点

为什么需要rune？
- Go字符串是UTF-8编码
- 中文等字符占用多个字节
- byte按字节遍历会乱码
- rune按字符遍历正确
*/

// ==================== 1. 字符串基础 ====================

func stringBasics() {
	fmt.Println("========== 1. 字符串基础 ==========")

	s := "Hello世界"

	fmt.Printf("字符串: %s\n", s)
	fmt.Printf("长度(字节数): %d\n", len(s))                // 11字节
	fmt.Printf("字符数: %d\n", utf8.RuneCountInString(s)) // 7个字符

	fmt.Println("\n字符串特点：")
	fmt.Println("1. 不可变：不能修改字符串的字节")
	fmt.Println("2. UTF-8编码")
	fmt.Println("3. len()返回字节数，不是字符数")
	fmt.Println("4. 可以用索引访问字节")

	// s[0] = 'h' // ❌ 错误：字符串不可变

	fmt.Println()
}

// ==================== 2. byte vs rune ====================

func byteVsRune() {
	fmt.Println("========== 2. byte vs rune ==========")

	s := "Hello世界"

	fmt.Println("byte遍历（按字节）：")
	for i := 0; i < len(s); i++ {
		fmt.Printf("%c ", s[i]) // 中文会乱码
	}
	fmt.Println()

	fmt.Println("\nrune遍历（按字符）：")
	for _, r := range s {
		fmt.Printf("%c ", r) // 正确显示中文
	}
	fmt.Println()

	fmt.Println("\n索引遍历 vs range遍历：")
	fmt.Println("for i := 0; i < len(s); i++  → byte遍历（错误）")
	fmt.Println("for _, r := range s          → rune遍历（正确）")

	fmt.Println("\nbyte vs rune：")
	fmt.Println("byte = uint8  → 1字节（0-255）")
	fmt.Println("rune = int32  → 4字节（Unicode码点）")

	fmt.Println()
}

// ==================== 3. 字符串转换 ====================

func stringConversion() {
	fmt.Println("========== 3. 字符串转换 ==========")

	s := "Hello世界"

	// string → []byte
	bytes := []byte(s)
	fmt.Printf("[]byte: %v\n", bytes)
	fmt.Printf("字节数: %d\n", len(bytes))

	// string → []rune
	runes := []rune(s)
	fmt.Printf("[]rune: %v\n", runes)
	fmt.Printf("字符数: %d\n", len(runes))

	// []byte → string
	s2 := string(bytes)
	fmt.Printf("bytes→string: %s\n", s2)

	// []rune → string
	s3 := string(runes)
	fmt.Printf("runes→string: %s\n", s3)

	fmt.Println("\n转换规则：")
	fmt.Println("1. string → []byte：按字节拆分")
	fmt.Println("2. string → []rune：按字符拆分")
	fmt.Println("3. []byte/[]rune → string：重新组合")

	fmt.Println()
}

// ==================== 4. 修改字符串 ====================

func modifyString() {
	fmt.Println("========== 4. 修改字符串 ==========")

	s := "hello"

	// 方法1：转为[]byte修改
	bytes := []byte(s)
	bytes[0] = 'H'
	s = string(bytes)
	fmt.Println("方法1（byte）:", s)

	// 方法2：转为[]rune修改中文
	s2 := "你好世界"
	runes := []rune(s2)
	runes[0] = '我'
	s2 = string(runes)
	fmt.Println("方法2（rune）:", s2)

	// 方法3：字符串拼接
	s3 := "Hello"
	s3 = s3 + " World"
	fmt.Println("方法3（拼接）:", s3)

	fmt.Println("\n⚠️  注意：")
	fmt.Println("1. 字符串不可变，修改需要转换")
	fmt.Println("2. 英文用[]byte，中文用[]rune")
	fmt.Println("3. 频繁拼接用strings.Builder")

	fmt.Println()
}

// ==================== 5. strings包常用函数 ====================

func stringsPackage() {
	fmt.Println("========== 5. strings包常用函数 ==========")

	s := "Hello World Go"

	// 包含
	fmt.Println("Contains 'World':", strings.Contains(s, "World"))

	// 前缀/后缀
	fmt.Println("HasPrefix 'Hello':", strings.HasPrefix(s, "Hello"))
	fmt.Println("HasSuffix 'Go':", strings.HasSuffix(s, "Go"))

	// 查找
	fmt.Println("Index 'World':", strings.Index(s, "World"))

	// 替换
	fmt.Println("Replace:", strings.Replace(s, "World", "Golang", 1))
	fmt.Println("ReplaceAll:", strings.ReplaceAll(s, "o", "0"))

	// 分割
	fmt.Println("Split:", strings.Split(s, " "))

	// 大小写
	fmt.Println("ToUpper:", strings.ToUpper(s))
	fmt.Println("ToLower:", strings.ToLower(s))

	// 去除空格
	s2 := "  Hello  "
	fmt.Println("Trim:", strings.Trim(s2, " "))
	fmt.Println("TrimSpace:", strings.TrimSpace(s2))

	// 连接
	words := []string{"Go", "is", "awesome"}
	fmt.Println("Join:", strings.Join(words, " "))

	fmt.Println()
}

// ==================== 6. strings.Builder高效拼接 ====================

func stringsBuilder() {
	fmt.Println("========== 6. strings.Builder高效拼接 ==========")

	// 低效方式：多次拼接
	s := ""
	for i := 0; i < 5; i++ {
		s += fmt.Sprintf("num%d ", i) // 每次都创建新字符串
	}
	fmt.Println("低效拼接:", s)

	// 高效方式：strings.Builder
	var builder strings.Builder
	for i := 0; i < 5; i++ {
		builder.WriteString(fmt.Sprintf("num%d ", i))
	}
	fmt.Println("高效拼接:", builder.String())

	// Builder的方法
	var b strings.Builder
	b.WriteString("Hello")
	b.WriteRune('世')
	b.WriteRune('界')
	b.WriteByte('!')
	fmt.Println("Builder结果:", b.String())

	fmt.Println("\nstrings.Builder优势：")
	fmt.Println("1. 避免频繁内存分配")
	fmt.Println("2. 性能更好")
	fmt.Println("3. 适合循环拼接")

	fmt.Println()
}

// ==================== 7. Unicode和UTF-8 ====================

func unicodeAndUTF8() {
	fmt.Println("========== 7. Unicode和UTF-8 ==========")

	s := "Hello世界"

	fmt.Println("字符详情：")
	for i, r := range s {
		fmt.Printf("索引:%d 字符:%c Unicode:U+%04X UTF-8:%d字节\n",
			i, r, r, utf8.RuneLen(r))
	}

	// 中文字符
	ch := '世'
	fmt.Printf("\n'世'字符:\n")
	fmt.Printf("  类型: rune (int32)\n")
	fmt.Printf("  Unicode: U+%04X\n", ch)
	fmt.Printf("  十进制: %d\n", ch)
	fmt.Printf("  UTF-8字节数: %d\n", utf8.RuneLen(ch))

	fmt.Println("\nUTF-8编码规则：")
	fmt.Println("ASCII字符：1字节")
	fmt.Println("中文字符：通常3字节")
	fmt.Println("Emoji等：4字节")

	fmt.Println()
}

// ==================== 8. 字符串实战：处理中文 ====================

func practiceChineseString() {
	fmt.Println("========== 8. 实战：处理中文 ==========")

	text := "Go语言很强大"

	// 1. 正确获取字符数
	charCount := utf8.RuneCountInString(text)
	fmt.Printf("文本: %s\n", text)
	fmt.Printf("字符数: %d\n", charCount)

	// 2. 截取前3个字符（正确）
	runes := []rune(text)
	if len(runes) >= 3 {
		fmt.Printf("前3个字符: %s\n", string(runes[:3]))
	}

	// 3. 反转字符串（支持中文）
	reversed := make([]rune, len(runes))
	for i, r := range runes {
		reversed[len(runes)-1-i] = r
	}
	fmt.Printf("反转: %s\n", string(reversed))

	// 4. 统计中文字符数
	chineseCount := 0
	for _, r := range text {
		if r >= 0x4e00 && r <= 0x9fa5 { // 中文Unicode范围
			chineseCount++
		}
	}
	fmt.Printf("中文字符数: %d\n", chineseCount)

	fmt.Println()
}

// ==================== 9. 常见陷阱 ====================

func commonPitfalls() {
	fmt.Println("========== 9. 常见陷阱 ==========")

	s := "Hello世界"

	fmt.Println("陷阱1：len()不是字符数")
	fmt.Printf("len(s) = %d (字节数)\n", len(s))
	fmt.Printf("字符数 = %d\n", utf8.RuneCountInString(s))

	fmt.Println("\n陷阱2：索引访问中文会乱码")
	fmt.Printf("s[0] = %c (正确)\n", s[0])
	fmt.Printf("s[5] = %c (乱码！)\n", s[5]) // 中文字符的一部分

	fmt.Println("\n陷阱3：字符串切片中文会断裂")
	// s[0:6] 可能切到中文字符中间
	fmt.Printf("s[0:6] = %s (可能乱码)\n", s[0:6])

	fmt.Println("\n✅ 正确做法：")
	fmt.Println("1. 统计字符：utf8.RuneCountInString()")
	fmt.Println("2. 遍历字符：for _, r := range s")
	fmt.Println("3. 操作字符：转为[]rune")

	fmt.Println()
}

// ==================== 10. Go vs C++ 字符串对比 ====================

func goVsCppStrings() {
	fmt.Println("========== 10. Go vs C++ 字符串对比 ==========")

	fmt.Println("Go字符串                   | C++字符串")
	fmt.Println("---------------------------|-----------------------")
	fmt.Println("✅ 不可变                  | ❌ 可变（std::string）")
	fmt.Println("✅ UTF-8原生支持           | ❌ 需要库支持")
	fmt.Println("✅ rune处理Unicode         | wchar_t/char16_t复杂")
	fmt.Println("✅ range自动解码           | 需手动处理")
	fmt.Println("✅ strings包功能丰富       | <string>和<algorithm>")
	fmt.Println("✅ strings.Builder高效     | std::stringstream")

	fmt.Println("\nGo处理中文的优势：")
	fmt.Println("1. UTF-8是默认编码")
	fmt.Println("2. rune让Unicode处理简单")
	fmt.Println("3. range自动处理多字节字符")
	fmt.Println("4. 标准库支持完善")

	fmt.Println()
}

// ==================== 总结 ====================

func main() {
	stringBasics()          // 字符串基础
	byteVsRune()            // byte vs rune
	stringConversion()      // 字符串转换
	modifyString()          // 修改字符串
	stringsPackage()        // strings包
	stringsBuilder()        // Builder拼接
	unicodeAndUTF8()        // Unicode和UTF-8
	practiceChineseString() // 实战：中文处理
	commonPitfalls()        // 常见陷阱
	goVsCppStrings()        // 对比C++

	fmt.Println("==================== 字符串和rune总结 ====================")
	fmt.Println("1. 字符串是不可变的UTF-8字节序列")
	fmt.Println("2. byte = 字节，rune = 字符（Unicode码点）")
	fmt.Println("3. len()返回字节数，不是字符数")
	fmt.Println("4. 用range遍历字符，用索引遍历字节")
	fmt.Println("5. 处理中文必须用rune")
	fmt.Println("6. 频繁拼接用strings.Builder")
	fmt.Println("7. strings包提供丰富的字符串操作")
	fmt.Println()
	fmt.Println("🎯 记住：英文用byte，中文用rune！")
}
