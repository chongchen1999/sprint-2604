# Week 1 · Day 7：复盘 + 查漏补缺

## 学习目标
巩固 Week 1 所有知识点，整理项目代码，推送到 GitHub。

## 上午：知识复盘（3.5h）

### 自测题（闭卷手写，不看文档）

**Go 语法：**
1. slice 和 array 的区别？append 在什么情况下会创建新底层数组？
2. interface 的内部结构是什么？nil interface 和 nil 值的 interface 有什么区别？
3. defer 的执行顺序？defer 中修改命名返回值会影响结果吗？
4. `errors.Is` 和 `errors.As` 的区别？什么时候用哪个？

**并发：**
5. 无缓冲 channel 和有缓冲 channel 的区别？分别在什么场景用？
6. 如何防止 goroutine 泄漏？列出 3 种常见泄漏场景。
7. context.WithCancel 和 context.WithTimeout 的区别？
8. sync.Mutex 和 sync.RWMutex 选择依据？

**网络/gRPC：**
9. Gin 中间件的执行顺序？`c.Next()` 和 `c.Abort()` 的区别？
10. gRPC 4 种通信模式分别适用什么场景？
11. gRPC Interceptor 和 Gin Middleware 的设计模式有何相似？

**工程/性能：**
12. internal 包的作用？为什么不把所有代码放 pkg？
13. Table-Driven Test 的好处？
14. pprof 能分析哪几种性能维度？
15. 什么是逃逸分析？如何减少堆分配？

### 薄弱点清单
```
对照自测题，将答不出或答不好的标记出来：
- [ ] 知识点 1：___
- [ ] 知识点 2：___
- [ ] 知识点 3：___
针对薄弱点，重新阅读相关材料，写代码验证。
```

## 下午：项目整理 + GitHub 推送（4h）

### Step 1：代码清理
```
检查所有代码：
- golangci-lint run 无 warning
- go test -race ./... 全部通过
- 删除无用文件和调试代码
- 确保所有 error 都被处理
```

### Step 2：README 编写
```
为 trading-demo 项目编写 README：
- 项目介绍（1-2 句话）
- 架构图（ASCII 或用 mermaid）
- 技术栈列表
- 快速开始（如何编译和运行）
- API 文档（请求/响应示例）
- 项目结构说明
```

### Step 3：GitHub 推送
```
git init
git add .
git commit -m "feat: trading demo - REST API, gRPC, concurrent crawler"
git remote add origin <your-repo-url>
git push -u origin main
```

### Step 4：Week 2 预习
```
提前安装好下周需要的环境：
- Docker Desktop
- Redis（docker run redis）
- PostgreSQL（docker run postgres）
- Kafka（docker-compose with zookeeper）
确保 Go 可以连接每个服务。
```

## 晚间：Week 1 总结笔记
```
用一页纸总结 Week 1 的核心收获：
- Go 语言：3 个最重要的概念
- 并发编程：最常用的 3 个模式
- 工程实践：最有价值的 3 个习惯
- 本周写了多少行 Go 代码？
- 下周最期待学什么？
```
