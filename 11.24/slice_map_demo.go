package main

import "fmt"

// 本文件：专门给有 C++ 基础的人理解 Go 的数组 / 切片 / map

// arrayDemo 展示 Go 的数组：长度是类型的一部分，值传递
func arrayDemo() {
	// 固定长度数组，类似 C++ 的 int a[3]，但 [3]int 和 [4]int 是两种不同类型
	var a [3]int
	a[0] = 10
	a[1] = 20
	a[2] = 30

	fmt.Println("array a:", a)

	// 数组是值传递，下面的 b 是拷贝，不会影响 a
	b := a
	b[0] = 999
	fmt.Println("array b (copy of a, modified):", b)
	fmt.Println("array a (unchanged):", a)
}

// sliceDemo 展示切片：相当于“对底层数组的一段视图”，更接近 C++ vector
func sliceDemo() {
	// 切片声明：[]int，注意没有长度
	// 下面的 s 相当于“长度 0，容量 0 的切片”，此时为 nil slice
	var s []int
	fmt.Println("nil slice s:", s, "len:", len(s), "cap:", cap(s))

	// 使用内置函数 make 创建切片：make([]T, len, cap)
	s = make([]int, 0, 5) // 长度 0，容量 5，有点像预留了 5 个位置的 vector
	fmt.Println("after make, s:", s, "len:", len(s), "cap:", cap(s))

	// 通过 append 追加元素，容量不够时 Go 会自动扩容并复制
	s = append(s, 1)
	s = append(s, 2, 3, 4)
	fmt.Println("after append, s:", s, "len:", len(s), "cap:", cap(s))

	// 切片再切片：s2 共享同一底层数组（注意和 C++ 子 vector 的差异）
	s2 := s[1:3] // 含下标 1，不含下标 3 => 元素 2, 3
	fmt.Println("s2 := s[1:3] =>", s2, "len:", len(s2), "cap:", cap(s2))

	// 修改 s2 会影响 s，因为它们指向同一底层数组
	s2[0] = 200
	fmt.Println("after modifying s2[0] = 200")
	fmt.Println("s:", s)
	fmt.Println("s2:", s2)
}

// mapDemo 展示 map：接近 C++ 的 unordered_map<string, int>
func mapDemo() {
	// 声明一个 map（零值是 nil，不能直接写入）
	var m map[string]int
	fmt.Println("nil map m:", m)

	// 使用 make 初始化 map
	m = make(map[string]int)

	// 插入 / 更新元素
	m["apple"] = 3
	m["banana"] = 5
	fmt.Println("map m:", m)

	// 读取：不存在的 key 不会崩溃，返回 value 类型的零值（这里是 0）
	v := m["orange"]
	fmt.Println("m[\"orange\"] (not exists):", v)

	// 想区分“key 不存在”和“value 恰好是 0”，需要用第二个返回值
	v2, ok := m["orange"] // ok == false 表示 key 不存在
	fmt.Println("m[\"orange\"] with ok:", v2, "ok:", ok)

	v3, ok := m["apple"]
	fmt.Println("m[\"apple\"] with ok:", v3, "ok:", ok)

	// 删除元素
	delete(m, "banana")
	fmt.Println("after delete banana, m:", m)

	// 遍历 map（遍历顺序是无序的，不保证稳定）
	for k, v := range m {
		fmt.Println("key:", k, "value:", v)
	}
}

func main() {
	fmt.Println("--- arrayDemo ---")
	arrayDemo()

	fmt.Println("\n--- sliceDemo ---")
	sliceDemo()

	fmt.Println("\n--- mapDemo ---")
	mapDemo()
}
