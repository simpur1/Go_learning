package main

import (
	"fmt"
	"time"
)

/*
==================== Select 非阻塞操作 ====================

非阻塞操作是指不会让程序等待的操作，通过 select + default 实现。

应用场景：
- 轮询检查
- 尝试性操作
- 防止阻塞主流程
- 实现超时前的快速检查

本文件包含：
1. 非阻塞接收
2. 非阻塞发送
3. 轮询模式
4. 尝试性操作
*/

func main() {
	fmt.Println("========== Select 非阻塞操作 ==========\n")

	// 1. 非阻塞接收
	nonBlockingReceive()

	// 2. 非阻塞发送
	nonBlockingSend()

	// 3. 轮询模式
	pollingPattern()

	// 4. 尝试性操作
	tryOperation()
}

// ==================== 1. 非阻塞接收 ====================
func nonBlockingReceive() {
	fmt.Println("========== 1. 非阻塞接收 ==========")

	ch := make(chan int, 3)

	// 先发送一些数据
	ch <- 1
	ch <- 2

	fmt.Println("尝试接收数据：")

	// 第1次接收：有数据
	select {
	case val := <-ch:
		fmt.Printf("  接收到: %d\n", val)
	default:
		fmt.Println("  channel 为空，跳过")
	}

	// 第2次接收：有数据
	select {
	case val := <-ch:
		fmt.Printf("  接收到: %d\n", val)
	default:
		fmt.Println("  channel 为空，跳过")
	}

	// 第3次接收：无数据
	select {
	case val := <-ch:
		fmt.Printf("  接收到: %d\n", val)
	default:
		fmt.Println("  ✓ channel 为空，跳过（非阻塞）")
	}

	fmt.Println("\n💡 对比阻塞接收：")
	fmt.Println("   阻塞：   val := <-ch  // 会一直等待")
	fmt.Println("   非阻塞： select { case val := <-ch: ... default: ... }")
	fmt.Println()
}

// ==================== 2. 非阻塞发送 ====================
func nonBlockingSend() {
	fmt.Println("========== 2. 非阻塞发送 ==========")

	ch := make(chan int, 2) // 缓冲区大小为 2

	fmt.Println("尝试发送数据到缓冲区为 2 的 channel：")

	// 第1次发送：成功
	select {
	case ch <- 1:
		fmt.Println("  ✓ 发送 1 成功")
	default:
		fmt.Println("  ✗ channel 已满，发送失败")
	}

	// 第2次发送：成功
	select {
	case ch <- 2:
		fmt.Println("  ✓ 发送 2 成功")
	default:
		fmt.Println("  ✗ channel 已满，发送失败")
	}

	// 第3次发送：失败（缓冲区已满）
	select {
	case ch <- 3:
		fmt.Println("  ✓ 发送 3 成功")
	default:
		fmt.Println("  ✗ channel 已满，发送失败（非阻塞）")
	}

	fmt.Printf("\n当前 channel 状态: %d/%d (已用/总容量)\n", len(ch), cap(ch))

	fmt.Println("\n💡 应用场景：")
	fmt.Println("   - 避免生产者被阻塞")
	fmt.Println("   - 实现丢弃策略（channel 满时丢弃）")
	fmt.Println("   - 流量控制")
	fmt.Println()
}

// ==================== 3. 轮询模式 ====================
func pollingPattern() {
	fmt.Println("========== 3. 轮询模式 ==========")

	ch1 := make(chan string, 1)
	ch2 := make(chan string, 1)
	stop := make(chan bool)

	// 模拟：2秒后发送数据
	go func() {
		time.Sleep(time.Second * 2)
		ch1 <- "ch1 的数据"
	}()

	// 轮询检查
	fmt.Println("开始轮询检查（每500ms检查一次）：")
	ticker := time.NewTicker(time.Millisecond * 500)
	defer ticker.Stop()

	count := 0
	for {
		select {
		case msg := <-ch1:
			fmt.Printf("\n✓ 收到数据: %s\n", msg)
			return
		case msg := <-ch2:
			fmt.Printf("\n✓ 收到数据: %s\n", msg)
			return
		case <-ticker.C:
			count++
			fmt.Printf("  [%d] 轮询中...（非阻塞检查）\n", count)
		case <-stop:
			fmt.Println("\n收到停止信号")
			return
		default:
			// 不做任何事，继续下一次循环
			// 注意：这里不加 default 也可以
		}

		// 限制轮询次数
		if count >= 5 {
			fmt.Println("\n轮询次数达到上限")
			return
		}
	}
}

// ==================== 4. 尝试性操作 ====================
func tryOperation() {
	fmt.Println("========== 4. 尝试性操作 ==========")

	// 模拟：并发安全的缓存
	cache := make(chan string, 1)

	fmt.Println("尝试写入缓存：")

	// 第1次写入：成功
	if trySet(cache, "value1") {
		fmt.Println("  ✓ 写入成功: value1")
	} else {
		fmt.Println("  ✗ 缓存已满，写入失败")
	}

	// 第2次写入：失败（缓存已满）
	if trySet(cache, "value2") {
		fmt.Println("  ✓ 写入成功: value2")
	} else {
		fmt.Println("  ✗ 缓存已满，写入失败")
	}

	fmt.Println("\n尝试读取缓存：")

	// 第1次读取：成功
	if val, ok := tryGet(cache); ok {
		fmt.Printf("  ✓ 读取成功: %s\n", val)
	} else {
		fmt.Println("  ✗ 缓存为空，读取失败")
	}

	// 第2次读取：失败（缓存已空）
	if val, ok := tryGet(cache); ok {
		fmt.Printf("  ✓ 读取成功: %s\n", val)
	} else {
		fmt.Println("  ✗ 缓存为空，读取失败")
	}

	fmt.Println("\n💡 说明：")
	fmt.Println("   - trySet/tryGet 是非阻塞的")
	fmt.Println("   - 失败时立即返回，不等待")
	fmt.Println("   - 适合实现尝试性逻辑")
	fmt.Println()
}

// 尝试写入（非阻塞）
func trySet(ch chan<- string, value string) bool {
	select {
	case ch <- value:
		return true
	default:
		return false
	}
}

// 尝试读取（非阻塞）
func tryGet(ch <-chan string) (string, bool) {
	select {
	case val := <-ch:
		return val, true
	default:
		return "", false
	}
}

/*
==================== 核心要点总结 ====================

1. 非阻塞接收：
   select {
   case val := <-ch:
       // 有数据，接收成功
   default:
       // 无数据，立即返回
   }

2. 非阻塞发送：
   select {
   case ch <- value:
       // channel 未满，发送成功
   default:
       // channel 已满，立即返回
   }

3. 非阻塞检查：
   select {
   case val, ok := <-ch:
       if !ok {
           // channel 已关闭
       }
   default:
       // 没有数据
   }

4. 实现模式：

   // 尝试接收
   func tryReceive(ch <-chan T) (T, bool) {
       select {
       case val := <-ch:
           return val, true
       default:
           var zero T
           return zero, false
       }
   }

   // 尝试发送
   func trySend(ch chan<- T, val T) bool {
       select {
       case ch <- val:
           return true
       default:
           return false
       }
   }

==================== 最佳实践 ====================

✅ Do:
   - 用于轮询检查
   - 用于尝试性操作
   - 用于防止阻塞主流程
   - 返回明确的成功/失败状态

❌ Don't:
   - 不要在紧密循环中使用（CPU 密集）
   - 不要过度依赖非阻塞（优先考虑阻塞+超时）
   - 不要忽略失败情况的处理

==================== 使用场景 ====================

✅ 适合使用非阻塞：

1. 轮询检查：
   for {
       select {
       case data := <-ch:
           process(data)
       default:
           // 做其他事情
       }
       time.Sleep(interval)  // ⚠️ 必须有延迟
   }

2. 尝试性操作：
   if trySend(ch, value) {
       // 发送成功
   } else {
       // 发送失败，走备选方案
   }

3. 快速检查：
   select {
   case <-done:
       return  // 立即返回
   default:
       // 继续工作
   }

❌ 不适合的场景：

1. 需要等待结果的场景（用阻塞+超时）
2. 高频检查（会浪费 CPU）
3. 必须处理的数据（不能丢弃）

==================== 性能考虑 ====================

1. CPU 使用：
   // ❌ 错误：疯狂消耗 CPU
   for {
       select {
       case val := <-ch:
           process(val)
       default:
           // 立即进入下一次循环
       }
   }

   // ✅ 正确：添加延迟
   for {
       select {
       case val := <-ch:
           process(val)
       default:
           time.Sleep(time.Millisecond * 100)
       }
   }

2. 替代方案：
   // 优先考虑：阻塞 + 超时
   select {
   case val := <-ch:
       process(val)
   case <-time.After(timeout):
       // 超时处理
   }

==================== 实际应用 ====================

1. 限流器：
   func tryAcquire(limiter chan struct{}) bool {
       select {
       case <-limiter:
           return true
       default:
           return false  // 超过限制
       }
   }

2. 缓存更新：
   func updateCache(cache chan Data, data Data) {
       select {
       case cache <- data:
           // 更新成功
       default:
           // 缓存满，丢弃旧数据
           <-cache
           cache <- data
       }
   }

3. 健康检查：
   select {
   case <-healthCheck:
       return healthy
   default:
       return unhealthy
   }

==================== 下一步学习 ====================

掌握非阻塞操作后，继续学习：
   → 04_select_patterns.go (常用模式)
   → 05_select_practical.go (实战应用)
*/
