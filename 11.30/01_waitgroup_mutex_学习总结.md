# WaitGroup 和 Mutex 学习总结 📚

**学习日期**: 2025年11月30日  
**文件**: `01_waitgroup_mutex.go`  
**核心主题**: Go并发同步原语

---

## 📖 内容概览

本文件包含 **10个完整示例**，覆盖WaitGroup、Mutex和RWMutex的核心用法。

| 序号 | 主题 | 关键概念 |
|------|------|---------|
| 1 | WaitGroup基础 | Add、Done、Wait |
| 2 | WaitGroup常见错误 | 错误用法和正确做法 |
| 3 | 没有Mutex的问题 | 竞态条件演示 |
| 4 | Mutex解决方案 | Lock/Unlock |
| 5 | Mutex最佳实践 | defer、封装 |
| 6 | RWMutex读写锁 | RLock/Lock |
| 7 | 死锁示例 | 避免死锁 |
| 8 | 实战：并发缓存 | 完整应用 |
| 9 | WaitGroup vs Channel | 对比分析 |
| 10 | 总结 | 核心要点 |

---

## 🎯 核心知识点

### 1. WaitGroup - 等待goroutine完成

#### 核心方法

```go
var wg sync.WaitGroup

wg.Add(1)    // 计数器+1
wg.Done()    // 计数器-1 (实际上是Add(-1))
wg.Wait()    // 阻塞，直到计数器为0
```

#### 标准使用模式

```go
var wg sync.WaitGroup

for i := 1; i <= 3; i++ {
    wg.Add(1)  // 主goroutine：在循环外Add
    
    go func(id int) {
        defer wg.Done()  // 子goroutine：用defer确保Done
        // 工作...
    }(i)
}

wg.Wait()  // 主goroutine：等待所有子goroutine完成
```

#### 工作原理

```
主goroutine:
  wg.Add(1) → 计数器 = 1
  wg.Add(1) → 计数器 = 2
  wg.Add(1) → 计数器 = 3
  wg.Wait() → 阻塞，等待计数器归零
  
子goroutines:
  Goroutine #1: defer wg.Done() → 计数器 3→2
  Goroutine #2: defer wg.Done() → 计数器 2→1
  Goroutine #3: defer wg.Done() → 计数器 1→0
  
主goroutine:
  计数器归零 → Wait()解除阻塞 → 继续执行
```

#### 常见错误

❌ **错误1：在goroutine内Add**
```go
// ❌ 错误
go func() {
    wg.Add(1)  // 可能在Wait()之后才执行
    defer wg.Done()
}()
wg.Wait()  // 可能在Add之前就Wait了
```

✅ **正确：在goroutine外Add**
```go
// ✅ 正确
wg.Add(1)  // 先Add
go func() {
    defer wg.Done()
}()
wg.Wait()
```

❌ **错误2：Add和Done不匹配**
- `Add(3)` 但只 `Done(2)` → 永久阻塞
- `Add(2)` 但 `Done(3)` → panic

---

### 2. Mutex - 互斥锁

#### 核心方法

```go
var mu sync.Mutex

mu.Lock()    // 加锁：获取独占访问权
// 临界区：只有一个goroutine能执行
mu.Unlock()  // 解锁：释放访问权
```

#### 为什么需要Mutex？

**问题**：`counter++` 不是原子操作

```go
counter++  // 实际分三步执行：
// 1. 读取counter的值
// 2. +1
// 3. 写回counter

// 多个goroutine同时执行会互相覆盖！
```

**没有Mutex的后果**：

```
1000个goroutine同时执行 counter++

Goroutine A: 读counter=0 → +1 → 写1
Goroutine B: 读counter=0 → +1 → 写1  ❌ 覆盖了A！
Goroutine C: 读counter=0 → +1 → 写1  ❌ 覆盖了A和B！

结果：counter ≈ 987 (丢失了13次操作)
期望：counter = 1000
```

**有Mutex的解决**：

```
1000个goroutine排队执行 counter++

Goroutine A: 🔒 Lock → 读0 → +1 → 写1 → Unlock 🔓
Goroutine B:          🔒 Lock → 读1 → +1 → 写2 → Unlock 🔓
Goroutine C:                   🔒 Lock → 读2 → +1 → 写3 → Unlock 🔓

结果：counter = 1000 ✅ 正确！
```

#### Mutex工作原理

```
Lock()的作用：
1. 检查锁是否可用
2. 如果可用 → 获得锁，继续执行
3. 如果被占用 → 阻塞等待

Unlock()的作用：
1. 释放锁
2. 唤醒等待队列中的goroutine
3. 让下一个goroutine获得锁
```

#### 形象类比

**公共厕所的门锁**：
- `Lock()` = 进去锁门 🔒
- 临界区 = 使用厕所 🚻
- `Unlock()` = 开锁出来 🔓
- 其他人 = 在门外等待 ⏳

---

### 3. Mutex最佳实践

#### ✅ 使用defer确保解锁

```go
func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()  // ✅ 用defer确保一定会解锁
    c.value++
}
```

**为什么用defer？**
- 即使函数panic，defer也会执行
- 避免忘记Unlock导致死锁
- 代码更清晰

#### ✅ 封装带锁的数据结构

```go
type SafeCounter struct {
    mu    sync.Mutex  // 私有字段
    value int         // 私有字段
}

// 对外提供线程安全的方法
func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *SafeCounter) Get() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}
```

**优势**：
- 锁和数据封装在一起
- 使用者不需要关心锁
- 避免忘记加锁

#### ✅ 锁的粒度尽可能小

```go
// ✅ 好：锁的范围小
mu.Lock()
counter++
mu.Unlock()
doSomethingElse()  // 不在锁内

// ❌ 差：锁的范围太大
mu.Lock()
counter++
doSomethingElse()  // 不需要锁保护
mu.Unlock()
```

#### ✅ 避免在持有锁时调用外部函数

```go
// ❌ 危险
mu.Lock()
externalFunc()  // 可能导致死锁
mu.Unlock()

// ✅ 安全
mu.Lock()
data := counter
mu.Unlock()
externalFunc(data)
```

#### ❌ 不要复制含有Mutex的结构体

```go
var mu sync.Mutex
mu2 := mu  // ❌ 错误！会破坏锁的状态

// ✅ 正确：使用指针
func doSomething(mu *sync.Mutex) {
    mu.Lock()
    defer mu.Unlock()
}
```

---

### 4. RWMutex - 读写锁

#### 核心概念

**读写锁允许多个读操作并发，但写操作独占。**

```go
var rwmu sync.RWMutex

// 读操作（可并发）
rwmu.RLock()    // 读锁
// 读取数据
rwmu.RUnlock()

// 写操作（独占）
rwmu.Lock()     // 写锁
// 修改数据
rwmu.Unlock()
```

#### 读写锁规则

| 操作 | 读锁 | 写锁 |
|------|------|------|
| **读锁** | ✅ 可同时持有 | ❌ 互斥 |
| **写锁** | ❌ 互斥 | ❌ 互斥 |

**简单理解**：
- 多个读者可以同时读书 📖📖📖
- 写者写书时，读者和其他写者都要等待 ✍️🚫

#### 使用场景

```go
type SafeMap struct {
    mu   sync.RWMutex
    data map[string]int
}

// 写操作：独占
func (m *SafeMap) Set(key string, value int) {
    m.mu.Lock()    // 写锁
    defer m.mu.Unlock()
    m.data[key] = value
}

// 读操作：共享
func (m *SafeMap) Get(key string) (int, bool) {
    m.mu.RLock()   // 读锁
    defer m.mu.RUnlock()
    value, ok := m.data[key]
    return value, ok
}
```

#### 适用场景

✅ **读多写少**：
- 缓存系统（读频繁，写少）
- 配置管理（读频繁，更新少）
- 统计数据（查询多，更新少）

❌ **写多读少**：
- 用普通Mutex更好

#### 性能对比

```
场景：100个读操作，1个写操作

使用Mutex：
所有操作串行 → 慢 🐢

使用RWMutex：
100个读操作可并发 → 快 🚀
1个写操作独占 → 正常
```

---

### 5. 死锁及避免

#### 死锁场景

**场景1：忘记解锁**
```go
var mu sync.Mutex
mu.Lock()
// 忘记 mu.Unlock()
mu.Lock()  // 死锁！同一个goroutine再次Lock
```

**场景2：互相等待**
```go
// Goroutine A
mu1.Lock()
mu2.Lock()  // 等待B释放mu2
mu2.Unlock()
mu1.Unlock()

// Goroutine B
mu2.Lock()
mu1.Lock()  // 等待A释放mu1
mu1.Unlock()
mu2.Unlock()

// 结果：A等B，B等A → 死锁！
```

#### 避免死锁的方法

✅ **1. 用defer确保解锁**
```go
mu.Lock()
defer mu.Unlock()  // 无论如何都会解锁
```

✅ **2. 按固定顺序获取多个锁**
```go
// 总是先锁mu1，再锁mu2
mu1.Lock()
defer mu1.Unlock()
mu2.Lock()
defer mu2.Unlock()
```

✅ **3. 使用Context超时**
```go
ctx, cancel := context.WithTimeout(context.Background(), time.Second)
defer cancel()
```

✅ **4. 使用race detector检测**
```bash
go run -race your_program.go
```

---

### 6. 实战：并发安全的缓存

#### 完整实现

```go
type Cache struct {
    mu   sync.RWMutex           // 读写锁
    data map[string]string      // 数据存储
}

func NewCache() *Cache {
    return &Cache{
        data: make(map[string]string),
    }
}

// 写操作
func (c *Cache) Set(key, value string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.data[key] = value
}

// 读操作
func (c *Cache) Get(key string) (string, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    value, ok := c.data[key]
    return value, ok
}

// 删除操作
func (c *Cache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.data, key)
}
```

#### 使用示例

```go
cache := NewCache()
var wg sync.WaitGroup

// 写goroutine
wg.Add(1)
go func() {
    defer wg.Done()
    cache.Set("user1", "张三")
    cache.Set("user2", "李四")
}()

// 读goroutines
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        if value, ok := cache.Get("user1"); ok {
            fmt.Printf("读取%d: %s\n", id, value)
        }
    }(i)
}

wg.Wait()
```

---

### 7. WaitGroup vs Channel

#### 对比表格

| 维度 | WaitGroup | Channel |
|------|-----------|---------|
| **主要用途** | 等待完成 | 通信传递 |
| **传递数据** | ❌ 不支持 | ✅ 支持 |
| **使用复杂度** | 简单 | 稍复杂 |
| **适用场景** | 简单同步 | 复杂协调 |

#### 使用场景

**WaitGroup适用**：
- ✅ 等待一组goroutine完成
- ✅ 不需要传递数据
- ✅ 简单的同步需求

**Channel适用**：
- ✅ goroutine间通信
- ✅ 需要传递数据
- ✅ 复杂的同步模式

#### 代码对比

**WaitGroup方式**：
```go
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
fmt.Println(results)
```

**Channel方式**：
```go
ch := make(chan int, 3)

for i := 0; i < 3; i++ {
    go func(id int) {
        ch <- id * id
    }(i)
}

results := make([]int, 0, 3)
for i := 0; i < 3; i++ {
    results = append(results, <-ch)
}
fmt.Println(results)
```

---

## 🎯 核心要点总结

### WaitGroup三件套

```
wg.Add(n)   → 计数器+n（主goroutine调用）
wg.Done()   → 计数器-1（子goroutines调用）
wg.Wait()   → 等待归零（主goroutine调用）
```

### Mutex工作流程

```
mu.Lock()    → 🔒 关门：获得独占权
临界区        → 🛡️  安全操作
mu.Unlock()  → 🔓 开门：释放独占权
```

### RWMutex优化

```
读锁（RLock） → 多个goroutine可同时持有
写锁（Lock）  → 独占，阻塞所有读和写
适用场景      → 读多写少
```

---

## 💡 关键理解

### 1. 并发 vs 并行

**并发（Concurrency）**：
- 多个任务**交替执行**
- 单核CPU可实现
- 看起来同时，实际切换

**并行（Parallelism）**：
- 多个任务**真正同时执行**
- 需要多核CPU
- 真正同时

### 2. 竞态条件

**什么是竞态条件？**
- 多个goroutine同时访问共享资源
- 至少一个在写操作
- 结果依赖于执行顺序

**如何避免？**
- 使用Mutex保护共享资源
- 使用Channel通信
- 使用原子操作（atomic包）

### 3. 临界区

**什么是临界区？**
- 访问共享资源的代码段
- 同一时间只能一个goroutine执行
- 需要Mutex保护

**临界区原则**：
- 尽可能小
- 避免调用外部函数
- 用defer确保解锁

---

## 🔍 常见问题

### Q1: WaitGroup计数器可以为负数吗？

❌ **不行！** 会panic。

```go
wg.Add(1)
wg.Done()
wg.Done()  // panic: sync: negative WaitGroup counter
```

### Q2: Mutex可以重入吗？

❌ **不行！** 同一个goroutine再次Lock会死锁。

```go
mu.Lock()
mu.Lock()  // 死锁！
```

### Q3: defer mu.Unlock()的位置？

✅ **紧跟在Lock()后面**

```go
mu.Lock()
defer mu.Unlock()  // 立即defer
// 临界区代码
```

### Q4: 什么时候用RWMutex？

✅ **读多写少的场景**

```
读操作 >> 写操作 → 用RWMutex
写操作频繁      → 用Mutex
```

### Q5: WaitGroup可以复用吗？

✅ **可以！** 计数器归零后可以再次Add。

```go
wg.Add(3)
// 3个goroutine...
wg.Wait()  // 等待完成

wg.Add(5)  // ✅ 可以再次使用
// 5个goroutine...
wg.Wait()
```

---

## 📝 最佳实践清单

### WaitGroup
- ✅ 在goroutine外Add
- ✅ 用defer调用Done
- ✅ Add和Done数量匹配
- ✅ 主goroutine调用Wait

### Mutex
- ✅ 用defer确保Unlock
- ✅ 临界区尽可能小
- ✅ 封装到结构体中
- ✅ 不要复制Mutex
- ✅ 避免在锁内调用外部函数

### RWMutex
- ✅ 读操作用RLock
- ✅ 写操作用Lock
- ✅ 读多写少场景使用
- ✅ 用defer确保解锁

### 通用
- ✅ 使用race detector测试
- ✅ 避免死锁
- ✅ 按固定顺序获取多个锁
- ✅ 考虑使用Channel替代锁

---

## 🎯 记忆口诀

```
WaitGroup管等待，Add Done Wait三件套
Mutex保护数据，Lock Unlock不能少
RWMutex读写分，读多写少用得妙
defer确保解锁，临界区要最小
竞态用锁防，死锁要避掉
```

---

## 🚀 进阶学习

### 下一步
1. ✅ Context上下文控制
2. ✅ 并发模式（Worker Pool、Pipeline等）
3. ✅ 实战项目（任务调度系统）

### 推荐资源
- Go并发编程实战
- The Go Programming Language (第8章)
- Go语言圣经（并发章节）

---

## 📊 学习检查清单

### WaitGroup
- [ ] 理解Add、Done、Wait的作用
- [ ] 知道WaitGroup的常见错误
- [ ] 能正确使用WaitGroup等待goroutine

### Mutex
- [ ] 理解什么是竞态条件
- [ ] 知道Lock/Unlock的作用
- [ ] 能正确使用Mutex保护共享资源
- [ ] 理解defer的重要性

### RWMutex
- [ ] 理解读锁和写锁的区别
- [ ] 知道RWMutex的适用场景
- [ ] 能正确使用RWMutex优化性能

### 实战
- [ ] 能实现并发安全的数据结构
- [ ] 知道如何避免死锁
- [ ] 理解WaitGroup和Channel的区别

---

**学习日期**: 2025年11月30日  
**总结创建**: 自动生成  
**文件状态**: ✅ 完成

**继续加油！掌握这些知识点，你就掌握了Go并发编程的基础！** 🚀💪
