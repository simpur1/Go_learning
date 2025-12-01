# Go map 详细说明（面向 C++ 程序员）

## 1. map 是什么？

Go 里的：

```go
map[string]int
```

大致对应 C++ 的：

```cpp
std::unordered_map<std::string, int>
```

- key 类型：`string`
- value 类型：`int`

本质就是一个“键值对”的哈希表。

---

## 2. 声明和初始化

### 2.1 只声明：得到的是 nil map

```go
var m map[string]int
fmt.Println("nil map m:", m)
```

- 这里的 `m` 是一个 **nil map**：
  - 类型是 `map[string]int`；
  - 但内部还没有分配实际的哈希表结构；
  - 类比 C++：像是 `std::unordered_map` 的指针还没 `new`。
- 对 nil map：
  - **读**是安全的（会得到零值，不会 panic）；
  - **写**（`m["key"] = 1`）会 panic，所以要先初始化。

### 2.2 使用 `make` 初始化 map

```go
m = make(map[string]int)
```

- `make(map[string]int)`：真正为 map 分配了一张哈希表；
- 之后就可以正常插入、更新、删除、遍历。

也可以写成一行字面量初始化：

```go
m2 := map[string]int{
    "apple":  3,
    "banana": 5,
}
```

---

## 3. 插入 / 更新元素

```go
m["apple"] = 3
m["banana"] = 5
fmt.Println("map m:", m)
```

- 如果 key 不存在：插入这个 key；
- 如果 key 已存在：更新 value。

对比 C++：

```cpp
std::unordered_map<std::string, int> m;
m["apple"] = 3;
```

行为非常接近。

---

## 4. 读取元素：不存在的 key 不会崩溃

### 4.1 普通读取：得到零值

```go
v := m["orange"]
fmt.Println("m[\"orange\"] (not exists):", v)
```

- 如果 `"orange"` 不在 map 里：
  - 不会抛异常，不会崩溃；
  - 返回 value 类型的**零值**。
- 对 `int` 来说，零值是 `0`；
- 所以这里 `v` 会是 `0`。

但是：

> 你无法仅通过 `v == 0` 判断是“真的存了 0”，还是“key 不存在”。

例如：

```go
m["count"] = 0
v := m["count"]    // 这里 v 也是 0
```

所以需要更安全的写法。

### 4.2 带 `ok` 的写法：同时拿值 + 是否存在

```go
v2, ok := m["orange"]
fmt.Println("m[\"orange\"] with ok:", v2, "ok:", ok)

v3, ok := m["apple"]
fmt.Println("m[\"apple\"] with ok:", v3, "ok:", ok)
```

规则：

- `v2, ok := m["orange"]`：
  - `v2`：读到的值（不存在时是 0）；
  - `ok`：bool，表示 key 是否存在。
- 如果 key 不存在：
  - `ok == false`；
  - `v2` 为零值（这里是 0）。
- 如果 key 存在：
  - `ok == true`；
  - `v3` 为真实存储的值（这里是 3）。

这种 `value, ok := ...` 的写法，在 Go 里非常常见，可以认为是**“安全版读取”**：

- `value`：值；
- `ok`：状态（是否存在、是否成功）。

---

## 5. 删除元素：`delete`

```go
delete(m, "banana")
fmt.Println("after delete banana, m:", m)
```

- `delete(m, key)`：从 map 中删除这个 key 对应的元素；
- 如果 key 不存在：`delete` 什么都不做，不会报错。

对应 C++：

```cpp
m.erase("banana");
```

---

## 6. 遍历 map

```go
for k, v := range m {
    fmt.Println("key:", k, "value:", v)
}
```

- 使用 `for ... range` 遍历 map；
- `k`：key；
- `v`：value；
- **遍历顺序是无序的，不保证稳定**，每次循环得到的顺序可能不同。

对 C++ 程序员的提醒：

- 类似 `unordered_map`，是哈希表，不是有序 map；
- 如果需要有序输出，需要单独对 key 做排序。

---

## 7. 典型用法总结

### 7.1 统计频次（类似 C++ 里的词频统计）

```go
func countWords(words []string) map[string]int {
    m := make(map[string]int)
    for _, w := range words {
        m[w]++ // 不存在时零值是 0，自增后就是 1
    }
    return m
}
```

这是 Go 里非常常见的模式：

- 利用“读取不存在 key 返回零值”的特性，直接 `m[w]++`；
- 不需要事先判断 key 是否存在。

### 7.2 安全读取并区分“0”与“不存在”

```go
v, ok := m["score"]
if !ok {
    fmt.Println("score not found")
} else {
    fmt.Println("score =", v)
}
```

### 7.3 判断 key 是否存在但不关心值

```go
_, ok := m["apple"]
if ok {
    fmt.Println("apple exists")
}
```

---

## 8. 和 C++ 的差异小结

- **声明与初始化**：
  - C++：`unordered_map<string, int> m;` 立即可用；
  - Go：`var m map[string]int` 得到的是 nil，需要 `m = make(map[string]int)`。

- **访问不存在的 key**：
  - C++：`m["k"]` 会插入一个默认值（0），改变容器；
  - Go：`m["k"]` 只是读，不改变 map，也不会崩，返回零值。

- **判断 key 是否存在**：
  - C++：用 `find` 与 `end()` 比较；
  - Go：用 `v, ok := m["k"]` 里的 `ok`。

- **遍历顺序**：
  - C++：`unordered_map` 遍历顺序不保证；`map` 按 key 排序；
  - Go：`map` 遍历顺序不保证，如需排序需要单独处理。

---

## 9. 小结

1. `map[K]V` 是 Go 里的哈希表，最常用的键值容器。
2. 使用前记得 `make` 初始化：`m := make(map[string]int)`。
3. 访问不存在的 key 不会崩溃，返回零值；
4. 通过 `v, ok := m[key]` 来区分“值是多少”和“key 是否存在”；
5. 删除用 `delete(m, key)`，遍历用 `for k, v := range m`；
6. 对有 C++ 背景的人来说，把它当成“带 `ok` 的 `unordered_map`”，上手会快很多。
