# 学习日志模板

> 建议每天记录学习进度，养成总结习惯

## 使用方法

1. 复制本模板，创建 `logs/YYYY-MM-DD.md`
2. 每天结束时填写
3. 每周回顾一次

---

## 学习日志 - YYYY-MM-DD

### 📅 基本信息
- **日期**: 2025-01-18
- **学习阶段**: Week 1 / Day 1
- **计划任务**: 注册Anthropic账号，理解Token概念
- **实际投入时间**: 3小时

---

### ✅ 今日成就

> 列出今天完成的具体任务

- [x] 注册Anthropic账号，获取API Key
- [x] 用curl成功调用API
- [x] 理解了Token概念
- [x] 完成第一个Go程序调用API
- [ ] 阅读Prompt Engineering（未完成，明天继续）

---

### 📚 新知识点

> 记录今天学到的核心概念

#### 1. Token不是字符！
- **定义**: LLM处理文本的最小单位
- **英文**: 1个词 ≈ 1-2 tokens
- **中文**: 1个字 ≈ 1-2 tokens
- **示例**: "Hello World" = 2 tokens，不是11个字符

#### 2. Context Window
- **定义**: 模型一次能处理的最大Token数
- **Claude-3.5-Sonnet**: 200k tokens
- **为什么重要**: 超出窗口会丢失早期消息
- **解决方案**: 需要实现上下文压缩

#### 3. Anthropic API调用
- **HTTP Header**: x-api-key, anthropic-version
- **消息格式**: messages数组，每条消息有role和content
- **响应格式**: content是数组，不是字符串

---

### 💻 实践代码

> 记录今天写的关键代码

#### day01_hello_claude.go

```go
func callClaude(prompt string) (string, error) {
    // 构造请求
    req := APIRequest{
        Model:     "claude-3-5-sonnet-20241022",
        MaxTokens: 1024,
        Messages: []Message{
            {Role: "user", Content: prompt},
        },
    }
    
    // HTTP调用...
    
    return apiResp.Content[0].Text, nil
}
```

**学到什么**:
- Anthropic的响应格式
- Content是数组而非字符串
- Token使用统计在Usage字段

---

### 🐛 遇到的问题

#### 问题1: API调用返回401错误

**现象**:
```
{"error":{"type":"authentication_error","message":"invalid x-api-key"}}
```

**原因**: 环境变量ANTHROPIC_API_KEY没有正确设置

**解决**:
```bash
export ANTHROPIC_API_KEY=sk-ant-xxx
```

#### 问题2: 中文Token计数不准确

**现象**: 用len()计算字符数作为Token数，结果差很多

**原因**: Token不是字符！需要用专门的tokenizer

**解决**: 使用Anthropic Tokenizer工具测试

**学到什么**: 永远不要假设Token=字符数

---

### 🤔 疑问与思考

> 记录还不理解或需要深入的问题

1. **Temperature如何精确控制输出随机性？**
   - 计划：明天测试不同Temperature值的效果

2. **为什么Content是数组而不是字符串？**
   - 猜测：支持多模态（文本+图片+工具调用）
   - 计划：明天学习Tool Calling时验证

3. **上下文窗口满了怎么办？**
   - 计划：Week 3学习上下文压缩时解决

---

### 📊 今日数据

- **代码行数**: 120行
- **API调用次数**: 15次
- **成功率**: 80%（3次失败是因为API Key问题）
- **Token消耗**: 约5000 tokens
- **阅读文档页数**: 20页

---

### 💡 收获与感悟

> 主观感受和启发

1. **理解Token是关键**
   - 之前以为Token就是字符，今天才发现完全不是
   - 这会影响成本估算和上下文管理

2. **API调用比想象的简单**
   - 就是普通的HTTP POST请求
   - Go的http.Client很好用

3. **错误信息很友好**
   - Anthropic的错误提示很清楚
   - 大部分问题看错误信息就能解决

---

### 🎯 明天计划

> 明确的TODO列表

- [ ] 手写SimpleAgent（支持多轮对话）
- [ ] 测试Agent的记忆能力
- [ ] 实现消息历史显示功能
- [ ] 阅读Prompt Engineering文档（30页）
- [ ] 尝试不同的System Prompt

---

### 📈 本周进度

> Week 1总览

| 任务 | 状态 | 备注 |
|------|------|------|
| Day 1: API调用 | ✅ 完成 | 比预期简单 |
| Day 2-3: SimpleAgent | ⏳ 进行中 | - |
| Day 4-5: Tool Calling | ⏳ 待开始 | - |
| Day 6-7: ReAct | ⏳ 待开始 | - |

**进度**: 1/7 天 (14%)

---

### 🔗 相关资源

> 今天用到的资源链接

- [Anthropic API文档](https://docs.anthropic.com/claude/reference/messages_post)
- [Token计数工具](https://platform.openai.com/tokenizer)
- [我的代码仓库](https://github.com/yourname/myagentsdk)

---

### 📝 额外笔记

> 其他想记录的内容

- 发现一个好用的VS Code插件：REST Client
- 同学推荐看《Prompt Engineering Guide》
- 明天要记得提前准备测试数据

---

## 回顾提示

### 每周回顾问题
1. 本周最大的收获是什么？
2. 遇到的最难的问题是什么？如何解决的？
3. 哪些知识点还不够扎实？
4. 下周重点学什么？

### 每月回顾问题
1. 这个月完成了哪些里程碑？
2. 与计划相比，进度如何？
3. 需要调整学习计划吗？
4. 下个月的目标是什么？

---

**记录时间**: 2025-01-18 22:00
**心情**: 😊 充实
**明天预期**: 完成SimpleAgent实现
