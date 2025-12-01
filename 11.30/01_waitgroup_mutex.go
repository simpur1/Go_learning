package main  //要明白一个知识点，go语言里面一个main函数实际上就是一个goroutine，goroutine指的是一个超轻量级线程

import (
	"fmt"
	"sync"  //sync是Go标准库中提供并发同步原语的核心包
			//当多个goroutine同时访问共享资源时，需要sync包来：①等待goroutine完成 ②保护共享数据 ③控制并发访问
	"time"
)

/*
==================== WaitGroup 和 Mutex 完全指南 ====================

核心概念：
1. WaitGroup - 等待一组goroutine完成
2. Mutex - 互斥锁，保护共享资源
3. RWMutex - 读写锁，读多写少场景优化

为什么需要它们？
- WaitGroup：主goroutine需要等待所有子goroutine完成
- Mutex：多个goroutine访问同一变量时防止竞态条件
- RWMutex：允许多个读操作并发，写操作独占
*/

// ==================== 1. WaitGroup 基础 ====================

func waitGroupBasic() {
	fmt.Println("========== 1. WaitGroup 基础 ==========")

	var wg sync.WaitGroup

	// 启动3个goroutine
	for i := 1; i <= 3; i++ {
		wg.Add(1) // 计数器+1

		go func(id int) {
			defer wg.Done() // 完成时计数器-1

			fmt.Printf("Goroutine %d 开始工作\n", id)
			time.Sleep(time.Second * time.Duration(id))      //time.Sleep()函数的作用是：暂停当前goroutine的执行，类似于“睡觉”
															 //time.Second * time.Duration(id)：将整数 id 转换为时间类型，然后乘以1秒，得到 id 秒的休眠时间
			fmt.Printf("Goroutine %d 完成工作\n", id)
		}(i)
	}

	fmt.Println("等待所有goroutine完成...")
	wg.Wait() // 阻塞，直到计数器为0
	fmt.Println("所有goroutine完成！\n")

	/*
		工作流程：
		1. wg.Add(1)    - 计数器+1
		2. go func()    - 启动goroutine
		3. defer wg.Done() - 完成时计数器-1
		4. wg.Wait()    - 等待计数器归零
	*/
}

// ==================== 2. WaitGroup 常见错误 ====================

func waitGroupErrors() {
	fmt.Println("========== 2. WaitGroup 常见错误 ==========")

	// ❌ 错误1：在goroutine内Add（竞态）
	fmt.Println("错误示范：在goroutine内Add")
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		go func(id int) {
			// wg.Add(1) // ❌ 错误！可能在Wait()之后才Add
			defer wg.Done()
			fmt.Printf("任务 %d\n", id)
		}(i)
	}
	// wg.Wait() // 可能在Add之前就Wait了

	fmt.Println("\n✅ 正确做法：在goroutine外Add")
	for i := 0; i < 3; i++ {
		wg.Add(1) // ✅ 在启动goroutine之前Add
		go func(id int) {
			defer wg.Done()
			fmt.Printf("任务 %d 完成\n", id)
		}(i)
	}
	wg.Wait()

	// ❌ 错误2：Add和Done不匹配
	fmt.Println("\n错误示范：Add和Done不匹配")
	fmt.Println("Add(3) 但只Done(2) → 永久阻塞")
	fmt.Println("Add(2) 但Done(3) → panic")

	fmt.Println()
}

// ==================== 3. 没有Mutex的问题 ====================

//这里用wg的原因是防止因为主goroutine不等待，而立即执行打印，1000个子goroutine还没来得及执行就结束了


func withoutMutex() {
	fmt.Println("========== 3. 没有Mutex的问题（竞态条件）==========")

	counter := 0
	var wg sync.WaitGroup

	// 1000个goroutine同时对counter+1
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			counter++ // 竞态条件！不是原子操作
		}()
	}

	wg.Wait()      
	fmt.Printf("期望值: 1000\n")
	fmt.Printf("实际值: %d （通常小于1000，因为竞态）\n", counter)

	fmt.Println("\n为什么？")
	fmt.Println("counter++ 实际上是三步：")
	fmt.Println("1. 读取counter的值")
	fmt.Println("2. 加1")
	fmt.Println("3. 写回counter")
	fmt.Println("多个goroutine同时执行，会互相覆盖！")

	fmt.Println()
}

// ==================== 4. Mutex 解决竞态条件 ====================

func withMutex() {
	fmt.Println("========== 4. Mutex 解决竞态条件 ==========")

	counter := 0
	var wg sync.WaitGroup
	var mu sync.Mutex // 互斥锁

	// 1000个goroutine同时对counter+1
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			mu.Lock()   // 加锁
			counter++   // 临界区：同一时间只有一个goroutine能执行
			mu.Unlock() // 解锁
		}()
	}

	wg.Wait()
	fmt.Printf("期望值: 1000\n")
	fmt.Printf("实际值: %d （正确！）\n", counter)

	fmt.Println("\nMutex工作原理：")
	fmt.Println("1. Lock()   - 获取锁，如果已被占用则等待")
	fmt.Println("2. 临界区   - 执行需要保护的代码")
	fmt.Println("3. Unlock() - 释放锁，让其他goroutine进入")

	fmt.Println()
}

// ==================== 5. Mutex 最佳实践 ====================

// 封装带锁的数据结构
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock() // 用defer确保一定会解锁
	c.value++
}

func (c *SafeCounter) Get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func mutexBestPractice() {
	fmt.Println("========== 5. Mutex 最佳实践 ==========")

	counter := &SafeCounter{}
	var wg sync.WaitGroup

	// 100个goroutine并发增加
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				counter.Inc()
			}
		}()
	}

	wg.Wait()
	fmt.Printf("最终值: %d\n", counter.Get())

	fmt.Println("\n最佳实践：")
	fmt.Println("1. ✅ 用defer确保解锁")
	fmt.Println("2. ✅ 锁的粒度尽可能小")
	fmt.Println("3. ✅ 避免在持有锁时调用外部函数")
	fmt.Println("4. ✅ 不要复制含有Mutex的结构体")

	fmt.Println()
}

// ==================== 6. RWMutex 读写锁 ====================

type SafeMap struct {
	mu   sync.RWMutex
	data map[string]int
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		data: make(map[string]int),
	}
}

func (m *SafeMap) Set(key string, value int) {
	m.mu.Lock() // 写锁（独占）
	defer m.mu.Unlock()
	m.data[key] = value
}

func (m *SafeMap) Get(key string) (int, bool) {
	m.mu.RLock() // 读锁（共享）
	defer m.mu.RUnlock()
	value, ok := m.data[key]
	return value, ok
}

func rwMutexDemo() {
	fmt.Println("========== 6. RWMutex 读写锁 ==========")

	m := NewSafeMap()
	var wg sync.WaitGroup

	// 1个写goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			m.Set(fmt.Sprintf("key%d", i), i)
			fmt.Printf("写入: key%d = %d\n", i, i)
			time.Sleep(time.Millisecond * 100)
		}
	}()

	// 5个读goroutine
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				if value, ok := m.Get("key0"); ok {
					fmt.Printf("  读取%d: key0 = %d\n", id, value)
				}
				time.Sleep(time.Millisecond * 50)
			}
		}(i)
	}

	wg.Wait()

	fmt.Println("\nRWMutex特点：")
	fmt.Println("1. RLock()  - 读锁，多个goroutine可同时持有")
	fmt.Println("2. Lock()   - 写锁，独占，阻塞所有读和写")
	fmt.Println("3. 适用场景：读多写少")
	fmt.Println("4. 性能优势：多个读操作可并发")

	fmt.Println()
}

// ==================== 7. 死锁示例 ====================

func deadlockExample() {
	fmt.Println("========== 7. 死锁示例 ==========")

	fmt.Println("示例1：忘记解锁")
	fmt.Println("var mu sync.Mutex")
	fmt.Println("mu.Lock()")
	fmt.Println("// 忘记 mu.Unlock()")
	fmt.Println("mu.Lock() // 死锁！同一个goroutine再次Lock")

	fmt.Println("\n示例2：互相等待")
	fmt.Println("goroutine A: Lock(mu1) → Lock(mu2)")
	fmt.Println("goroutine B: Lock(mu2) → Lock(mu1)")
	fmt.Println("→ 死锁！互相等待对方释放锁")

	fmt.Println("\n避免死锁：")
	fmt.Println("1. ✅ 用defer确保解锁")
	fmt.Println("2. ✅ 按固定顺序获取多个锁")
	fmt.Println("3. ✅ 使用超时机制")
	fmt.Println("4. ✅ 运行时检测：go run -race")

	fmt.Println()
}

// ==================== 8. 实战：并发安全的缓存 ====================

type Cache struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string]string),
	}
}

func (c *Cache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
	fmt.Printf("缓存写入: %s = %s\n", key, value)
}

func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.data[key]
	return value, ok
}

func (c *Cache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.data, key)
	fmt.Printf("缓存删除: %s\n", key)
}

func cacheDemo() {
	fmt.Println("========== 8. 实战：并发安全的缓存 ==========")

	cache := NewCache()
	var wg sync.WaitGroup

	// 写入goroutine
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 5; i++ {
			cache.Set(fmt.Sprintf("user%d", i), fmt.Sprintf("张%d", i))
			time.Sleep(time.Millisecond * 100)
		}
	}()

	// 读取goroutine
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Millisecond * 150) // 等待一些数据写入
			for j := 0; j < 5; j++ {
				key := fmt.Sprintf("user%d", j)
				if value, ok := cache.Get(key); ok {
					fmt.Printf("  读取%d: %s = %s\n", id, key, value)
				}
				time.Sleep(time.Millisecond * 50)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("缓存演示完成！")

	fmt.Println()
}

// ==================== 9. WaitGroup vs Channel ====================

func waitGroupVsChannel() {
	fmt.Println("========== 9. WaitGroup vs Channel ==========")

	fmt.Println("WaitGroup 适用场景：")
	fmt.Println("1. ✅ 等待一组goroutine完成")
	fmt.Println("2. ✅ 不需要传递数据")
	fmt.Println("3. ✅ 简单的同步")

	fmt.Println("\nChannel 适用场景：")
	fmt.Println("1. ✅ goroutine间通信")
	fmt.Println("2. ✅ 需要传递数据")
	fmt.Println("3. ✅ 复杂的同步模式")

	fmt.Println("\n示例对比：")

	// WaitGroup方式
	fmt.Println("\nWaitGroup方式：")
	var wg sync.WaitGroup
	results := make([]int, 3)
	mu := sync.Mutex{}

	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			result := id * id
			mu.Lock()
			results[id] = result
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	fmt.Println("结果:", results)

	// Channel方式
	fmt.Println("\nChannel方式：")
	ch := make(chan int, 3)
	for i := 0; i < 3; i++ {
		go func(id int) {
			ch <- id * id
		}(i)
	}

	results2 := make([]int, 0, 3)
	for i := 0; i < 3; i++ {
		results2 = append(results2, <-ch)
	}
	fmt.Println("结果:", results2)

	fmt.Println()
}

// ==================== 10. 总结 ====================

func main() {
	waitGroupBasic()     // WaitGroup基础
	waitGroupErrors()    // 常见错误
	withoutMutex()       // 竞态条件
	withMutex()          // Mutex解决
	mutexBestPractice()  // 最佳实践
	rwMutexDemo()        // 读写锁
	deadlockExample()    // 死锁
	cacheDemo()          // 实战：缓存
	waitGroupVsChannel() // 对比

	fmt.Println("==================== 总结 ====================")
	fmt.Println("1. WaitGroup - 等待goroutine完成")
	fmt.Println("   - Add(n)  计数+n")
	fmt.Println("   - Done()  计数-1")
	fmt.Println("   - Wait()  等待计数归零")
	fmt.Println()
	fmt.Println("2. Mutex - 互斥锁")
	fmt.Println("   - Lock()   加锁")
	fmt.Println("   - Unlock() 解锁")
	fmt.Println("   - 用defer确保解锁")
	fmt.Println()
	fmt.Println("3. RWMutex - 读写锁")
	fmt.Println("   - RLock()/RUnlock() 读锁（共享）")
	fmt.Println("   - Lock()/Unlock()   写锁（独占）")
	fmt.Println("   - 读多写少场景")
	fmt.Println()
	fmt.Println("🎯 记住：用WaitGroup等待，用Mutex保护，用RWMutex优化！")
}
