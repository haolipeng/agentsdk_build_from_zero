---
name: security-audit
description: 应用安全审计清单，覆盖 OWASP Top 10 和常见安全漏洞
allowed-tools: ["Read", "Grep"]
triggers:
  - type: always
  - type: keyword
    keywords: ["安全", "security", "漏洞", "vulnerability", "audit"]
---

# 应用安全审计指南

## 🔒 OWASP Top 10 (2021)

### A01:2021 – 访问控制失效

#### 检查要点
- [ ] 所有 API 端点都有适当的权限检查
- [ ] 使用基于角色的访问控制 (RBAC)
- [ ] 实施最小权限原则
- [ ] 防止垂直和水平权限提升

**常见漏洞：**
```go
// ❌ 不安全：没有权限检查
func DeleteUser(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("id")
    db.Delete("users", userID)  // 任何人都可以删除！
}

// ✅ 安全：验证权限
func DeleteUser(w http.ResponseWriter, r *http.Request) {
    userID := r.URL.Query().Get("id")
    currentUser := GetCurrentUser(r)

    // 检查是否为管理员或用户本人
    if !currentUser.IsAdmin() && currentUser.ID != userID {
        http.Error(w, "Forbidden", http.StatusForbidden)
        return
    }

    db.Delete("users", userID)
}
```

### A02:2021 – 加密失败

#### 检查要点
- [ ] 传输层使用 HTTPS/TLS 1.2+
- [ ] 敏感数据加密存储
- [ ] 使用强加密算法（AES-256, RSA-2048+）
- [ ] 密钥管理安全

**示例：**
```go
// ❌ 不安全：明文存储密码
type User struct {
    Password string  // 危险！
}

// ✅ 安全：使用 bcrypt 哈希
import "golang.org/x/crypto/bcrypt"

type User struct {
    PasswordHash string
}

func (u *User) SetPassword(password string) error {
    hash, err := bcrypt.GenerateFromPassword(
        []byte(password),
        bcrypt.DefaultCost,
    )
    if err != nil {
        return err
    }
    u.PasswordHash = string(hash)
    return nil
}

func (u *User) CheckPassword(password string) bool {
    err := bcrypt.CompareHashAndPassword(
        []byte(u.PasswordHash),
        []byte(password),
    )
    return err == nil
}
```

### A03:2021 – 注入攻击

#### SQL 注入
- [ ] 使用参数化查询
- [ ] 永远不要拼接 SQL 字符串
- [ ] 使用 ORM 时注意原生查询

**示例：**
```go
// ❌ SQL 注入漏洞
func GetUser(username string) (*User, error) {
    query := fmt.Sprintf(
        "SELECT * FROM users WHERE username = '%s'",
        username,  // 危险！
    )
    // 攻击者输入: admin' OR '1'='1
    return db.Query(query)
}

// ✅ 参数化查询
func GetUser(username string) (*User, error) {
    query := "SELECT * FROM users WHERE username = ?"
    return db.Query(query, username)  // 安全
}
```

#### 命令注入
```go
// ❌ 命令注入漏洞
func PingHost(host string) error {
    cmd := exec.Command("ping", "-c", "1", host)
    // 攻击者输入: 8.8.8.8; rm -rf /
    return cmd.Run()  // 危险！
}

// ✅ 输入验证
func PingHost(host string) error {
    // 验证 IP 地址格式
    ip := net.ParseIP(host)
    if ip == nil {
        return errors.New("invalid IP address")
    }

    cmd := exec.Command("ping", "-c", "1", ip.String())
    return cmd.Run()
}
```

#### NoSQL 注入
```go
// ❌ MongoDB 注入
func FindUser(filter map[string]interface{}) (*User, error) {
    // 攻击者可以传入: {"$ne": null}
    return collection.FindOne(ctx, filter)  // 危险！
}

// ✅ 验证查询结构
func FindUser(username string) (*User, error) {
    filter := bson.M{"username": username}  // 只允许指定字段
    return collection.FindOne(ctx, filter)
}
```

### A04:2021 – 不安全设计

#### 检查要点
- [ ] 实施深度防御策略
- [ ] 安全需求在设计阶段考虑
- [ ] 使用威胁建模
- [ ] 限制资源消耗

**示例：**
```go
// ✅ 速率限制
import "golang.org/x/time/rate"

type RateLimiter struct {
    limiter *rate.Limiter
}

func NewRateLimiter(r rate.Limit, b int) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(r, b),
    }
}

func (rl *RateLimiter) Allow(w http.ResponseWriter, r *http.Request) bool {
    if !rl.limiter.Allow() {
        http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
        return false
    }
    return true
}
```

### A05:2021 – 安全配置错误

#### 检查要点
- [ ] 禁用不必要的功能和端口
- [ ] 移除默认账户和密码
- [ ] 错误消息不泄露敏感信息
- [ ] 安全头部配置正确

**示例：**
```go
// ✅ 安全的 HTTP 头部
func SecurityHeaders(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("X-Content-Type-Options", "nosniff")
        w.Header().Set("X-Frame-Options", "DENY")
        w.Header().Set("X-XSS-Protection", "1; mode=block")
        w.Header().Set("Strict-Transport-Security",
            "max-age=31536000; includeSubDomains")
        w.Header().Set("Content-Security-Policy",
            "default-src 'self'")

        next.ServeHTTP(w, r)
    })
}

// ❌ 泄露敏感信息的错误
func HandleError(err error) string {
    return fmt.Sprintf("Error: %v", err)  // 可能泄露内部信息
}

// ✅ 通用错误消息
func HandleError(err error) string {
    log.Printf("Internal error: %v", err)  // 记录到日志
    return "An error occurred"  // 返回通用消息
}
```

### A06:2021 – 易受攻击和过时的组件

#### 检查要点
- [ ] 定期更新依赖包
- [ ] 监控安全公告
- [ ] 移除未使用的依赖
- [ ] 使用已知安全的版本

**工具：**
```bash
# 检查 Go 依赖的漏洞
go list -json -m all | nancy sleuth

# 更新依赖
go get -u ./...
go mod tidy

# 审计依赖
govulncheck ./...
```

### A07:2021 – 身份识别和认证失败

#### 检查要点
- [ ] 实施多因素认证 (MFA)
- [ ] 使用强密码策略
- [ ] 保护 session 标识符
- [ ] 限制登录尝试次数

**示例：**
```go
// ✅ 登录尝试限制
type LoginAttemptTracker struct {
    attempts map[string]*Attempts
    mu       sync.Mutex
}

type Attempts struct {
    Count     int
    LastAttempt time.Time
    LockedUntil time.Time
}

func (t *LoginAttemptTracker) AllowLogin(username string) bool {
    t.mu.Lock()
    defer t.mu.Unlock()

    att, exists := t.attempts[username]
    if !exists {
        t.attempts[username] = &Attempts{}
        return true
    }

    // 检查是否被锁定
    if time.Now().Before(att.LockedUntil) {
        return false
    }

    // 检查尝试次数
    if att.Count >= 5 {
        att.LockedUntil = time.Now().Add(15 * time.Minute)
        return false
    }

    return true
}

func (t *LoginAttemptTracker) RecordFailedAttempt(username string) {
    t.mu.Lock()
    defer t.mu.Unlock()

    if _, exists := t.attempts[username]; !exists {
        t.attempts[username] = &Attempts{}
    }

    t.attempts[username].Count++
    t.attempts[username].LastAttempt = time.Now()
}
```

### A08:2021 – 软件和数据完整性失败

#### 检查要点
- [ ] 验证下载文件的签名
- [ ] 使用 CI/CD 管道安全检查
- [ ] 防止反序列化攻击
- [ ] 代码签名

### A09:2021 – 安全日志和监控失效

#### 检查要点
- [ ] 记录所有安全相关事件
- [ ] 日志包含足够的上下文
- [ ] 实施实时告警
- [ ] 定期审查日志

**示例：**
```go
// ✅ 结构化安全日志
import "log/slog"

func LogSecurityEvent(event string, user string, ip string) {
    slog.Info("security_event",
        "event", event,
        "user", user,
        "ip", ip,
        "timestamp", time.Now(),
    )
}

// 关键事件记录
func HandleLogin(username, password, ip string) {
    user, err := AuthenticateUser(username, password)
    if err != nil {
        LogSecurityEvent("login_failed", username, ip)
        // 不要透露用户是否存在
        return errors.New("invalid credentials")
    }

    LogSecurityEvent("login_success", username, ip)
    return nil
}
```

### A10:2021 – 服务器端请求伪造 (SSRF)

#### 检查要点
- [ ] 验证所有外部 URL
- [ ] 使用白名单限制目标
- [ ] 禁止访问内部资源
- [ ] 使用网络隔离

**示例：**
```go
// ❌ SSRF 漏洞
func FetchURL(url string) ([]byte, error) {
    resp, err := http.Get(url)  // 危险！用户可以访问内部服务
    // 攻击者输入: http://localhost:6379/
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}

// ✅ URL 白名单验证
var allowedHosts = map[string]bool{
    "api.example.com": true,
    "cdn.example.com": true,
}

func FetchURL(urlStr string) ([]byte, error) {
    u, err := url.Parse(urlStr)
    if err != nil {
        return nil, errors.New("invalid URL")
    }

    // 检查协议
    if u.Scheme != "https" {
        return nil, errors.New("only HTTPS allowed")
    }

    // 检查主机白名单
    if !allowedHosts[u.Host] {
        return nil, errors.New("host not allowed")
    }

    // 禁止访问内网
    if isPrivateIP(u.Host) {
        return nil, errors.New("private IP not allowed")
    }

    resp, err := http.Get(urlStr)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    return io.ReadAll(resp.Body)
}

func isPrivateIP(host string) bool {
    ip := net.ParseIP(host)
    if ip == nil {
        return false
    }
    return ip.IsPrivate() || ip.IsLoopback()
}
```

## 🛡️ 其他安全最佳实践

### 1. 输入验证

```go
// ✅ 白名单验证
func ValidateUsername(username string) error {
    // 只允许字母、数字、下划线
    matched, _ := regexp.MatchString(`^[a-zA-Z0-9_]{3,20}$`, username)
    if !matched {
        return errors.New("invalid username format")
    }
    return nil
}

// ✅ 文件上传验证
func ValidateUpload(file multipart.File, header *multipart.FileHeader) error {
    // 检查文件大小
    if header.Size > 10*1024*1024 {  // 10MB
        return errors.New("file too large")
    }

    // 检查文件类型（不要只检查扩展名！）
    buffer := make([]byte, 512)
    _, err := file.Read(buffer)
    if err != nil {
        return err
    }
    file.Seek(0, 0)  // 重置文件指针

    contentType := http.DetectContentType(buffer)
    allowedTypes := map[string]bool{
        "image/jpeg": true,
        "image/png":  true,
        "image/gif":  true,
    }

    if !allowedTypes[contentType] {
        return errors.New("invalid file type")
    }

    return nil
}
```

### 2. CSRF 防护

```go
// ✅ CSRF Token 验证
func ValidateCSRFToken(r *http.Request, expected string) bool {
    token := r.Header.Get("X-CSRF-Token")
    if token == "" {
        token = r.FormValue("csrf_token")
    }

    return subtle.ConstantTimeCompare(
        []byte(token),
        []byte(expected),
    ) == 1
}
```

### 3. XSS 防护

```go
// ✅ 输出编码
import "html/template"

func RenderTemplate(w http.ResponseWriter, data interface{}) {
    tmpl := template.Must(template.ParseFiles("template.html"))
    // template 包自动转义 HTML
    tmpl.Execute(w, data)
}

// ❌ 直接输出用户内容
fmt.Fprintf(w, "<div>%s</div>", userInput)  // XSS 漏洞！

// ✅ 手动转义
import "html"
fmt.Fprintf(w, "<div>%s</div>", html.EscapeString(userInput))
```

### 4. 安全的随机数

```go
// ❌ 不安全的随机数
import "math/rand"
token := rand.Int()  // 可预测！

// ✅ 密码学安全的随机数
import "crypto/rand"

func GenerateToken(length int) (string, error) {
    b := make([]byte, length)
    _, err := rand.Read(b)
    if err != nil {
        return "", err
    }
    return base64.URLEncoding.EncodeToString(b), nil
}
```

## 📋 安全审计清单

### 应用层
- [ ] 所有输入都经过验证
- [ ] 输出都经过正确编码
- [ ] 使用参数化查询
- [ ] 实施访问控制
- [ ] 敏感数据加密
- [ ] 使用 HTTPS
- [ ] 配置安全头部
- [ ] 实施 CSRF 防护
- [ ] 限制文件上传
- [ ] 安全的会话管理

### 认证授权
- [ ] 强密码策略
- [ ] 密码安全存储
- [ ] 登录尝试限制
- [ ] 会话超时
- [ ] 安全的 cookie 配置
- [ ] 多因素认证
- [ ] 最小权限原则

### 数据保护
- [ ] 传输加密 (TLS)
- [ ] 静态数据加密
- [ ] 敏感信息脱敏
- [ ] 安全的密钥管理
- [ ] 数据备份加密

### 运维安全
- [ ] 定期更新依赖
- [ ] 漏洞扫描
- [ ] 安全日志记录
- [ ] 监控和告警
- [ ] 事件响应计划
- [ ] 定期安全审计

## 🔧 安全工具

```bash
# 静态分析
gosec ./...
semgrep --config=p/security-audit ./...

# 依赖检查
govulncheck ./...
nancy sleuth < go.list

# 秘密扫描
trufflehog git file://.

# 容器安全
trivy image myapp:latest
```

## 📚 参考资源

- [OWASP Top 10](https://owasp.org/www-project-top-ten/)
- [OWASP Go Secure Coding Practices](https://github.com/OWASP/Go-SCP)
- [CWE Top 25](https://cwe.mitre.org/top25/)
- [Go Security Policy](https://golang.org/security)

---

**记住**：安全是持续的过程，不是一次性的任务。定期审计，及时更新，保持警惕。
