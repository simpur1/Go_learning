# Go 并发入门：从 goroutine 到 channel（超详细新手笔记）

> 本文是我 2025-11-23 当天学习 Go 的笔记整理，主要记录自己从零理解 goroutine 和 channel 的过程，适合刚入门 Go 并发的同学参考。

---

## 一、为什么我对 Go 感兴趣？

简单几条我个人的感受：

- **并发很强**：语言层面就提供了 `goroutine` 和 `channel`，写高并发比手动玩线程、锁要舒服很多。
- **编译快、部署简单**：编译成一个可执行文件，丢到服务器上就能跑。
- **标准库很实用**：`fmt`、`time`、`net/http` 等都有，写 demo、写小服务都很顺手。

这一天主要是围绕“并发”来玩了两个小例子：

- 用 goroutine 并发执行一个函数。
- 用 channel 在多个 goroutine 之间做同步。

下面是我的理解过程。

---

## 二、第一个并发示例：goroutine（`goroutine_demo.go`）

这个例子的目标是：**开启两个 goroutine，并发执行同一个函数 `say`**。

### 2.1 示例代码

```go
package main

import (
    "fmt"
    "time"
)

func say(name string) {
    for i := 0; i < 5; i++ {
        fmt.Println(name, "=>", i)
        time.Sleep(200 * time.Millisecond)
    }
}

func main() {
    go say("goroutine-1")
    go say("goroutine-2")

    fmt.Println("main start")
    time.Sleep(2 * time.Second)
    fmt.Println("main end")
}
```

### 2.2 `go` 关键字到底干了什么？

先对比两种调用方式：

- 普通调用：

  ```go
  say("goroutine-1")
  ```

  当前函数（比如 `main`）会**等 `say` 完全执行结束**，才会继续往下走。

- 并发调用：

  ```go
  go say("goroutine-1")
  ```

  加上 `go` 之后，Go 会开启一个新的 **goroutine** 在后台执行 `say`，
  而当前函数 **不会等待** 这个调用执行完，直接往下执行后面的代码。

在这个例子里：

```go
go say("goroutine-1")
go say("goroutine-2")
```

表示我同时派出两个“工人”去执行 `say`：

- 它们是**并发**执行的，输出会交错出现；
- 而 `main` 自己继续往下执行 `fmt.Println("main start")` 等代码。

### 2.3 `time.Sleep` 的两个作用

这个例子里一共用到了两处 `time.Sleep`：

#### 2.3.1 在 `say` 里：放慢输出节奏

```go
time.Sleep(200 * time.Millisecond)
```

- 含义：让当前 goroutine **暂停 200 毫秒（0.2 秒）**。
- 目的：纯粹是为了**放慢打印速度**，这样两个 goroutine 的输出就不会一闪而过，更容易观察到交错效果。

#### 2.3.2 在 `main` 里：防止主函数过早退出

```go
time.Sleep(2 * time.Second)
```

- 含义：让 `main` 函数“睡” 2 秒。
- 目的：**给后台 goroutine 留时间干活**。如果 `main` 很快结束、程序退出了，正在跑的 goroutine 也会被一起结束掉。

可以简单理解为：

- `go`：派小弟去干活，自己先往下走。
- `time.Sleep`（在 `main`）：老大在门口等一会儿，别太快关门，让小弟有时间干完一点活。

### 2.4 `Millisecond` 是什么？

单词拆开：

- `Milli`：千分之一。
- `Second`：秒。

所以：

- `Millisecond` = 毫秒 = **1/1000 秒**。
- 在 Go 里，`time.Millisecond` 是一个时间单位，表示 1 毫秒。

例子中的：

```go
200 * time.Millisecond
```

就是 200 毫秒，也就是 **0.2 秒**。

---

## 三、第二个示例：channel 同步（`gochannel_demo.go`）

第二个例子在 goroutine 的基础上，引入了 **channel**，不再依赖“睡多久”去猜 goroutine 是否结束，而是通过“发信号”的方式精确同步。

### 3.1 示例代码

```go
package main

import (
    "fmt"
)

func worker(id int, done chan bool) {
    fmt.Println("worker", id, "start")
    // 假装干点活
    for i := 0; i < 3; i++ {
        fmt.Println("worker", id, "step", i)
    }
    fmt.Println("worker", id, "done")
    done <- true // 告诉外面：我干完了
}

func main() {
    done := make(chan bool, 2) // 带缓冲的 channel，容量为 2

    go worker(1, done)
    go worker(2, done)

    <-done // 等第一个 worker 完成
    <-done // 等第二个 worker 完成

    fmt.Println("all workers done")
}
```

整体目标：

1. 启动两个 `worker` goroutine 并发干活。
2. 每个 worker 干完后往 `done` 这个 channel 里发一个信号。
3. `main` 通过从 channel 里接收两个信号，确定“两个人都干完了”，最后打印 `all workers done`。

### 3.2 `chan bool` 是什么类型？

```go
done chan bool
```

可以理解为：

- `chan bool` 是一种**可以传递 bool 值的管道类型**。
- 它支持两种基本操作：
  - `done <- true`：往管道里**发送**一个值。
  - `<-done`：从管道里**接收**一个值。

### 3.3 创建 channel：`make(chan bool, 2)`

```go
done := make(chan bool, 2)
```

这行代码的意思是：

- 创建一个 **带缓冲的 channel**，容量为 2。
- 它内部可以先存放最多 2 个 `bool` 值。
- 在缓冲没满之前，`done <- true` 这种发送操作不会阻塞。

可以把它想象成一个**能装 2 张纸条的小盒子**。

### 3.4 worker 里发送信号：`done <- true`

在 `worker` 函数中：

```go
done <- true
```

- 含义：向 channel `done` 里**发送一个 `true`**。
- 类比：往“收条箱”里丢一张纸条，表示“我干完了”。

两个 worker 都会执行这一句，所以总共会往 `done` 里发两次 `true`。

### 3.5 main 里接收信号：`<-done`

在 `main` 函数中：

```go
<-done
<-done
```

- 每一个 `<-done` 表示：**从 channel 里接收一个值**。
- 如果当前 channel 里暂时还没有值，这里就会**阻塞等待**，直到有某个 goroutine 往里发送了数据。

连续两个 `<-done` 表明：

1. 要等到收到**第一张“完成纸条”**，才算通过第一个同步点；
2. 再等到收到**第二张纸条**，才算两个人都干完。

只有这两次接收都成功，程序才会继续往下执行：

```go
fmt.Println("all workers done")
```

这就实现了：“**准确等两个 worker 都结束，而不是睡一个大概的时间**”。

### 3.6 与单纯用 `time.Sleep` 的对比

- `time.Sleep` 的思路：
  - 猜一个时间，比如“估计 2 秒够了”。
  - 只要时间到了就继续往下执行，不管 goroutine 实际上是不是已经干完。

- channel 的思路：
  - 每个 goroutine 干完后主动**发一个完成信号**。
  - 主 goroutine 精确地**等待指定数量的信号**，完全不用猜时间。

显然第二种方式更稳、更可控，也更体现 Go 并发模型的威力。

---

## 四、同一文件夹里可以有多个 `main` 吗？

这一天学习过程中遇到的一个常见问题是：

> 在同一个文件夹（比如 `e:\Go\11.23`）里，能不能有多个包含 `func main()` 的 Go 文件？

结论分两种情况：

### 4.1 一起编译时：一个包只能有一个 `main`

在目录 `e:\Go\11.23` 里，我有两个文件：

- `goroutine_demo.go`，里面有一个 `func main()`。
- `gochannel_demo.go`，里面也有一个 `func main()`。

并且它们的包头都是：

```go
package main
```

如果我在这个目录下执行：

```bash
go run .
```

Go 会把当前目录下所有 `package main` 的 `.go` 文件**一起编译**，这时候就会报错：

```text
main redeclared in this block
```

也就是说：

- 对同一个包（这里是 `package main`）来说，
- 如果一起编译，**只能有一个入口函数 `main()`**。

### 4.2 分开运行：可以在一个目录里放很多 demo

学习阶段，其实更推荐这样玩：

- 同一目录下放多个 demo 文件，每个都有自己的 `main()`；
- 运行时**指定单个文件**，而不是用 `go run .`。

例如：

```bash
# 运行 goroutine 示例
 go run goroutine_demo.go

# 运行 channel 示例
 go run gochannel_demo.go
```

这样做的好处：

- 代码都在同一个学习目录里，方便管理；
- 每个 demo 独立运行，互不影响；
- 不用为了下一个示例而删掉上一个的代码。

可以记一个小口诀：

- **“一个包一个入口，但可以有很多 demo 文件”**。
- 通过 `go run 某个文件.go`，选择你想运行的那个入口。

---

## 五、我的小结与后续计划

这一天主要收获：

1. 会写最基本的 Go 程序：`package main` + `func main()`。
2. 初步理解了 goroutine：
   - `go someFunc()` 可以并发执行一个函数；
   - 主 goroutine 不会等它结束就继续往下走。
3. 理解了 `time.Sleep`、`time.Millisecond` 等时间相关的概念：
   - `time.Sleep(200 * time.Millisecond)` = 暂停 200 毫秒；
   - 在并发示例中，既可以用来放慢输出，也可以暂时“拖住”主函数不让它退出。
4. 初步掌握了 channel 的用法：
   - `chan bool` 代表一个可以传递 `bool` 的管道；
   - `done <- true` 表示发送完成信号；
   - `<-done` 表示阻塞式接收信号；
   - 可以用 channel 来**精确等待多个 goroutine 的完成**，而不是单纯依赖 `Sleep`。
5. 搞清楚了“同一文件夹多个 `main`”的问题：
   - 同一包里一起编译时，只能有一个 `main()`；
   - 但学习时可以在一个目录里放很多 demo，通过 `go run 某个文件.go` 单独运行。

接下来，我打算继续在这个目录下增加更多示例，比如：

- 基础语法复习：变量、分支、循环、`slice`、`map` 等；
- 更多并发玩法：无缓冲 channel、`select` 多路复用等；
- 用 `net/http` 写一个最简单的 Web 服务。

也欢迎你在评论区交流你的 Go 学习经验，互相督促进步。
