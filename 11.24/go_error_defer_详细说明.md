# Go 的多返回值、error 与 defer 说明（基于 error_defer_demo.go）

本文基于以下示例代码：

```go
package main

import (
    "fmt"
    "os"
)

// fileSize 返回给定路径文件的大小（字节），以及可能的错误
// 返回值：(int64, error)
// - 正常：返回文件大小，err 为 nil
// - 出错：返回 0，err 为非 nil
func fileSize(path string) (int64, error) {
    // 尝试打开文件
    f, err := os.Open(path)
    if err != nil {
        // 打开失败，直接把错误返回给调用者
        return 0, err
    }

    // 使用 defer 确保在函数结束前关闭文件
    // 无论后面是正常 return 还是中途出错，都会执行 f.Close()
    defer f.Close()

    // 获取文件信息
    info, err := f.Stat()
    if err != nil {
        // 获取信息失败，同样返回错误
        return 0, err
    }

    // 一切正常，返回文件大小和 nil 错误
    return info.Size(), nil
}

func main() {
    // (1) 先测试一个不存在的文件，观察 error 的样子
    size, err := fileSize("not_exist.txt")

    if err != nil {
        fmt.Println("fileSize error (not_exist.txt):", err)
    } else {
        fmt.Println("not_exist.txt size =", size)
    }

    // (2) 再测试一个真实存在的文件
    realFile := "slice_map_demo.go"

    size2, err := fileSize("E\\Go\\11.24\\slice_map_demo.go")

    if err != nil {
        fmt.Println("fileSize error (", "E\\Go\\11.24\\slice_map_demo.go", "):", err)
    } else {
        fmt.Println(realFile, "size =", size2)
    }
}
```

---

## 1. 多返回值：`(int64, error)`

### 1.1 函数定义中的多返回值

```go
func fileSize(path string) (int64, error) { ... }
```

- Go 支持原生的多返回值：这里是 **两个返回值**：
  - 第一个：`int64`，表示文件大小（字节）。
  - 第二个：`error`，表示是否出错以及错误信息。
- 约定俗成：
  - `err == nil`：没有错误；
  - `err != nil`：有错误，`err` 内部带有错误描述。

### 1.2 调用时接收多个返回值

```go
size, err := fileSize("not_exist.txt")
```

- `size`：接收 `int64` 结果。
- `err`：接收 `error` 结果。

然后配合：

```go
if err != nil {
    // 处理错误
} else {
    // 使用 size 正常逻辑
}
```

这是一种典型的 Go 风格：

> **函数返回 (result, error)，调用端马上检查 error，再决定是否继续。**

---

## 2. `error` 类型与 `nil`

### 2.1 `error` 是一个接口类型

- `error` 是 Go 内置的接口类型，用来表示错误。常见创建方式：

  ```go
  err := fmt.Errorf("some error message")
  ```

- 任何实现了 `Error() string` 方法的类型，都可以作为 `error` 使用。

### 2.2 `nil` 的含义

- `nil` 是 Go 的关键字，表示“空值 / 没有值”。
- 对 `error` 来说：
  - `err == nil`：没有发生错误；
  - `err != nil`：有一个具体的错误对象。

在示例中：

```go
// 出错路径
if err != nil {
    return 0, err
}

// 正常路径
return info.Size(), nil
```

- 出错时返回 `(0, 非 nil 的 err)`。
- 成功时返回 `(文件大小, nil)`。

---

## 3. `defer`：函数结束前必定执行

### 3.1 `defer` 基本语义

```go
defer f.Close()
```

- 含义：**将 `f.Close()` 这次调用“延迟”到当前函数 `fileSize` 返回前再执行。**
- 无论后续是：
  - 正常执行到 `return info.Size(), nil`；
  - 中途遇到错误，执行 `return 0, err`；
- 在真正返回给调用者之前，Go 都会自动执行 `f.Close()`。

这和 C++ 里的 RAII 思想相似：

- C++：对象在离开作用域时自动析构（在析构函数里 `close()`）。
- Go：通过 `defer` 显式写出“函数结束时要执行的清理操作”。

### 3.2 多个 `defer` 的执行顺序（补充）

- 如果有多个 `defer`，按照 **后注册的先执行（LIFO 栈）**。
- 本示例只有一个 `defer`，所以只需知道“函数结束前一定会执行”。

---

## 4. 标准错误处理模式：`if err != nil { ... }`

### 4.1 在 `fileSize` 里

```go
f, err := os.Open(path)
if err != nil {
    return 0, err
}
```

- 调用 `os.Open` 可能失败（文件不存在、权限问题等）。
- 通过 `if err != nil` 检查错误：
  - 如果有错误：**立刻返回**，把错误交给上层处理；
  - 如果没有错误：继续往下执行。

同理：

```go
info, err := f.Stat()
if err != nil {
    return 0, err
}
```

### 4.2 在 `main` 里

```go
size, err := fileSize("not_exist.txt")

if err != nil {
    fmt.Println("fileSize error (not_exist.txt):", err)
} else {
    fmt.Println("not_exist.txt size =", size)
}
```

- 这里也是同样的模式：
  - 有错误：打印错误信息；
  - 无错误：使用 `size` 做正常逻辑。

第二次调用：

```go
size2, err := fileSize("E\\Go\\11.24\\slice_map_demo.go")

if err != nil {
    fmt.Println("fileSize error (", "E\\Go\\11.24\\slice_map_demo.go", "):", err)
} else {
    fmt.Println(realFile, "size =", size2)
}
```

本质一样，只是输出文案不同。

**总结这段模式：**

```go
result, err := someFunc(...)
if err != nil {
    // 处理错误（打印、返回、封装后再返回等）
    return
}
// 正常逻辑
```

这就是 Go 世界里“代替 try/catch 的常见写法”。

---

## 5. 标准库调用：`os.Open` 与 `File.Stat`

### 5.1 `os.Open`

```go
f, err := os.Open(path)
```

- 打开名为 `path` 的文件，返回：
  - `f *os.File`：文件句柄；
  - `err error`：错误。
- 出错时：
  - `f == nil`；
  - `err != nil`，包含系统错误信息（比如“找不到文件”）。

### 5.2 `File.Stat`

```go
info, err := f.Stat()
```

- 读取文件的元信息（大小、修改时间等）。
- 成功：
  - `info` 为 `os.FileInfo` 接口，`info.Size()` 返回文件大小。
  - `err == nil`。
- 失败：
  - `err != nil`，按错误处理流程返回。

---

## 6. 小结：这一段代码体现的 Go 风格

1. **用多返回值表达结果 + 错误**：
   - 函数签名直接写 `(T, error)`，而不是用异常或全局错误码。
2. **用 `error` 而不是 `try/catch`**：
   - `if err != nil { ... }` 这种模式在 Go 代码中极其常见。
3. **用 `defer` 管理资源释放**：
   - 打开文件后立刻 `defer f.Close()`，保证函数无论怎么返回，文件都会被关闭。
4. **错误尽早返回（early return）**：
   - 在 `fileSize` 中，出错立刻 `return 0, err`，正常逻辑保持在最外层，减少嵌套。 
5. **调用方根据 `err` 决定打印错误还是处理正常结果**：
   - `main` 函数里两次调用 `fileSize`，演示了“文件不存在”和“文件存在”两种分支。

理解这段代码，就基本掌握了 Go 中：

- 多返回值；
- `error` 的使用；
- `nil` 的含义；
- `defer` 的典型用法；
- 以及标准的 `if err != nil` 错误处理模式。
