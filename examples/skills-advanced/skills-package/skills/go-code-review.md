---
name: go-code-review
description: Go 语言代码审查标准和最佳实践
allowed-tools: ["Read", "Grep", "Write"]
triggers:
  - type: keyword
    keywords: ["代码审查", "code review", "review", "审查"]
  - type: file_pattern
    pattern: "**/*.go"
  - type: context
    condition: "during /review"
---

# Go 代码审查指南

## 📋 审查清单

### 1. 代码结构

#### ✅ 包组织
- [ ] 包名使用小写单词，不使用下划线或驼峰
- [ ] 包功能单一，职责明确
- [ ] 避免循环依赖
- [ ] internal 包用于内部实现

**示例：**
```go
// ✅ 好的包名
package user
package httputil
package jsonrpc

// ❌ 不好的包名
package userPackage
package user_service
package HTTPUtil
```

#### ✅ 文件组织
- [ ] 相关功能放在同一文件
- [ ] 文件大小适中（通常 < 500 行）
- [ ] 测试文件命名 `*_test.go`
- [ ] 示例函数放在 `example_test.go`

### 2. 错误处理

#### ✅ 错误检查
- [ ] **所有**错误必须检查
- [ ] 使用 `errors.Is()` 和 `errors.As()` 判断错误类型
- [ ] 错误信息要有上下文，便于调试
- [ ] 不要使用 `panic()` 处理常规错误

**正确示例：**
```go
// ✅ 良好的错误处理
func ProcessFile(path string) error {
    data, err := os.ReadFile(path)
    if err != nil {
        return fmt.Errorf("failed to read file %s: %w", path, err)
    }

    if err := processData(data); err != nil {
        return fmt.Errorf("failed to process data: %w", err)
    }

    return nil
}

// ✅ 使用 errors.Is 判断
if errors.Is(err, os.ErrNotExist) {
    // 处理文件不存在的情况
}

// ✅ 使用 errors.As 获取特定错误类型
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Printf("Path error: %s\n", pathErr.Path)
}
```

**错误示例：**
```go
// ❌ 忽略错误
data, _ := os.ReadFile(path)  // 危险！

// ❌ 仅记录日志，不返回错误
if err != nil {
    log.Println(err)
    return nil  // 错误被吞噬
}

// ❌ 过度使用 panic
if err != nil {
    panic(err)  // 仅在不可恢复的情况下使用
}
```

### 3. 并发安全

#### ✅ 数据竞争
- [ ] 使用 `go run -race` 检测数据竞争
- [ ] 共享数据使用互斥锁或通道保护
- [ ] 不要在闭包中使用循环变量（Go 1.22 之前）

**示例：**
```go
// ✅ 使用互斥锁保护共享数据
type SafeCounter struct {
    mu    sync.Mutex
    count int
}

func (c *SafeCounter) Inc() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.count++
}

// ✅ 使用通道通信
func worker(jobs <-chan int, results chan<- int) {
    for job := range jobs {
        results <- process(job)
    }
}

// ❌ 数据竞争
type Counter struct {
    count int  // 多个 goroutine 同时访问
}

func (c *Counter) Inc() {
    c.count++  // 危险！
}
```

#### ✅ Goroutine 泄漏
- [ ] 确保 goroutine 能够退出
- [ ] 使用 `context.Context` 控制生命周期
- [ ] 检查通道是否会被关闭

**示例：**
```go
// ✅ 使用 context 控制 goroutine
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            return  // 正确退出
        case <-time.After(time.Second):
            doWork()
        }
    }
}

// ❌ Goroutine 泄漏
func worker() {
    for {
        time.Sleep(time.Second)
        doWork()  // 永远不会退出
    }
}
```

### 4. 性能优化

#### ✅ 内存分配
- [ ] 预分配切片容量
- [ ] 重用对象（sync.Pool）
- [ ] 避免不必要的内存拷贝

**示例：**
```go
// ✅ 预分配切片
users := make([]User, 0, 100)  // 容量 100

// ✅ 使用 strings.Builder
var b strings.Builder
for _, s := range strings {
    b.WriteString(s)
}
result := b.String()

// ❌ 频繁扩容
var users []User
for i := 0; i < 10000; i++ {
    users = append(users, getUser(i))  // 多次扩容
}

// ❌ 字符串拼接
var result string
for _, s := range strings {
    result += s  // 每次创建新字符串
}
```

#### ✅ 避免过早优化
- [ ] 先保证正确性
- [ ] 使用 `pprof` 找出真正的瓶颈
- [ ] 基准测试验证优化效果

### 5. 测试覆盖

#### ✅ 单元测试
- [ ] 测试覆盖率 > 80%
- [ ] 测试函数命名 `TestXxx`
- [ ] 使用表驱动测试
- [ ] 测试边界条件和错误情况

**示例：**
```go
// ✅ 表驱动测试
func TestAdd(t *testing.T) {
    tests := []struct {
        name string
        a, b int
        want int
    }{
        {"positive", 1, 2, 3},
        {"negative", -1, -2, -3},
        {"zero", 0, 0, 0},
        {"mixed", -1, 2, 1},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Add(tt.a, tt.b)
            if got != tt.want {
                t.Errorf("Add(%d, %d) = %d, want %d",
                    tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

#### ✅ Mock 和接口
- [ ] 使用接口提高可测试性
- [ ] 使用 mock 隔离外部依赖

### 6. 代码风格

#### ✅ 命名规范
- [ ] 变量名简短且有意义
- [ ] 导出标识符首字母大写
- [ ] 接口名通常以 `er` 结尾
- [ ] 缩写词保持大写一致

**示例：**
```go
// ✅ 好的命名
type Reader interface { ... }
type HTTPServer struct { ... }
var userID string

// ❌ 不好的命名
type Readerrr interface { ... }
type HttpServer struct { ... }  // 应该是 HTTPServer
var userId string               // 应该是 userID
```

#### ✅ 注释规范
- [ ] 导出标识符必须有文档注释
- [ ] 注释以标识符名称开头
- [ ] 包文档放在 `doc.go` 或主文件

**示例：**
```go
// ✅ 好的注释
// User represents a registered user in the system.
type User struct { ... }

// GetUser retrieves a user by ID from the database.
func GetUser(id string) (*User, error) { ... }

// ❌ 不好的注释
// get user
func GetUser(id string) (*User, error) { ... }
```

### 7. 安全性

#### ✅ 输入验证
- [ ] 验证所有外部输入
- [ ] 防止 SQL 注入（使用参数化查询）
- [ ] 防止路径遍历攻击
- [ ] 限制输入大小

#### ✅ 密码安全
- [ ] 使用 `bcrypt` 或 `argon2` 哈希密码
- [ ] 永远不要存储明文密码
- [ ] 使用安全的随机数生成器

**示例：**
```go
// ✅ 安全的密码哈希
import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )
    return string(hash), err
}

// ✅ 参数化查询
db.Query("SELECT * FROM users WHERE id = ?", userID)

// ❌ SQL 注入风险
query := fmt.Sprintf("SELECT * FROM users WHERE id = '%s'", userID)
db.Query(query)  // 危险！
```

## 🔍 常见问题

### 1. 何时使用指针？

```go
// ✅ 需要修改接收者
func (u *User) SetName(name string) {
    u.Name = name  // 修改原对象
}

// ✅ 大型结构体
type LargeStruct struct {
    // 很多字段
}
func (l *LargeStruct) Process() { ... }  // 避免拷贝

// ✅ 小型结构体可以用值接收者
type Point struct {
    X, Y int
}
func (p Point) Distance() float64 { ... }
```

### 2. 何时使用 defer？

```go
// ✅ 资源清理
func ProcessFile(path string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()  // 确保文件关闭

    // 处理文件...
    return nil
}

// ⚠️ defer 在循环中
for _, path := range paths {
    f, _ := os.Open(path)
    defer f.Close()  // 所有文件在函数结束时才关闭！

    // 解决方案：使用闭包
    func() {
        f, _ := os.Open(path)
        defer f.Close()
        // 处理文件
    }()
}
```

### 3. nil 切片 vs 空切片

```go
// ✅ 两者功能相同，优先使用 nil
var s []int  // nil 切片，推荐
s := []int{} // 空切片，不推荐

// JSON 序列化区别：
// nil -> null
// []int{} -> []
```

## 📊 工具推荐

1. **静态分析**
   ```bash
   golangci-lint run
   go vet ./...
   staticcheck ./...
   ```

2. **格式化**
   ```bash
   gofmt -s -w .
   goimports -w .
   ```

3. **测试**
   ```bash
   go test -race ./...
   go test -cover ./...
   go test -bench=. ./...
   ```

4. **性能分析**
   ```bash
   go test -cpuprofile=cpu.prof -memprofile=mem.prof
   go tool pprof cpu.prof
   ```

## 🎯 审查优先级

1. **🔴 高优先级**
   - 安全漏洞
   - 数据竞争
   - Goroutine 泄漏
   - 未处理的错误

2. **🟡 中优先级**
   - 性能问题
   - 测试覆盖
   - 代码重复

3. **🟢 低优先级**
   - 命名规范
   - 注释完整性
   - 代码风格

## 📚 参考资源

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md)
- [Go Proverbs](https://go-proverbs.github.io/)

---

**记住**：好的代码审查不仅关注问题，更要分享知识和最佳实践。
