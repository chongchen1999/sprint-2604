# Week 4 · Day 7：模拟面试 + 简历整理 + 总复盘

## 学习目标
完成面试全准备，整理简历和 GitHub，做最后的查漏补缺。

## 上午：模拟面试（4h）

### Round 1：自我介绍 + 项目深挖（30min）

```
准备 2 分钟自我介绍模板：
"我最近一段时间系统学习了 Go 后端开发和分布式系统，
做了一个迷你量化交易回测平台作为综合实战项目。
这个项目用 Go 实现了微服务架构，包括行情服务、订单服务、策略回测服务，
技术栈涵盖 gRPC、Kafka、PostgreSQL、ClickHouse、Redis，
部署在 K8s 上，有完整的 Prometheus + Grafana 监控和 OpenTelemetry 链路追踪。
我希望加入 Alpha 团队，将 AI 和金融交易结合起来。"

项目深挖准备：
- 为什么选这个技术栈？每个组件的选型理由
- 遇到了什么技术难题？怎么解决的？
- 如果再做一次，有什么会改进？
- 项目的 QPS 和延迟指标？
- 如何保证数据一致性？
```

### Round 2：Go 语言 + 并发（30min）
```
预期问题：
1. 讲讲 GMP 调度模型
2. Channel 的底层实现
3. Goroutine 泄漏的常见原因和排查方法
4. sync.Pool 的使用场景和注意事项
5. Context 的作用和传播机制
```

### Round 3：分布式系统 + 中间件（30min）
```
预期问题：
1. CAP 定理，你的系统是 CP 还是 AP？
2. Raft 选举流程，网络分区怎么处理？
3. Kafka 消息丢失的场景和解决方案
4. Redis 分布式锁的实现和注意事项
5. 数据库事务隔离级别，MVCC 原理
```

### Round 4：系统设计（45min）
```
题目：设计一个实时行情推送系统
按 4S 框架回答：Scenario → Service → Storage → Scale
要求画出架构图，讲清楚每个组件的作用
讨论：高可用、容错、扩展性
```

### Round 5：可观测性 + DevOps（15min）
```
预期问题：
1. 你们的监控体系是怎么搭的？
2. 线上服务 P99 延迟突增，怎么排查？
3. 如何做灰度发布？
4. CI/CD 流水线包含哪些步骤？
```

## 下午：简历 + GitHub 整理（4h）

### 简历技术项目部分
```
项目：迷你量化交易回测平台
角色：独立开发
技术栈：Go、gRPC、Gin、Kafka、PostgreSQL、ClickHouse、Redis、
        etcd、Docker、Kubernetes、Prometheus、Grafana、
        OpenTelemetry、Jaeger、Loki、GitHub Actions

项目描述：
- 基于微服务架构的量化交易回测平台，包含行情处理、订单管理、策略回测三个核心服务
- 使用 Kafka 构建实时行情管道，ClickHouse 存储历史行情，支持 K 线聚合查询
- 实现简易撮合引擎，支持限价单自动撮合，用 PostgreSQL 事务保证数据一致性
- 搭建完整可观测性体系：Prometheus 监控 + Grafana 看板 + OpenTelemetry 追踪 + Loki 日志
- Docker + K8s 部署，GitHub Actions CI/CD 流水线

技术亮点：
- Kafka 行情管道吞吐量 X 万条/秒，端到端延迟 < 100ms
- 批量写入 ClickHouse 性能优化，10 万条行情写入 < 2 秒
- 全链路追踪覆盖 HTTP → gRPC → DB → Redis → Kafka
```

### GitHub 仓库检查清单
```
- [ ] README 完整：架构图、技术栈、Quick Start、API 文档
- [ ] 代码整洁：golangci-lint 无 warning
- [ ] 测试通过：go test -race ./... 全绿
- [ ] CI 绿灯：GitHub Actions badge 显示 passing
- [ ] 有截图：Grafana Dashboard、Jaeger Trace、Loki Logs
- [ ] 提交历史干净：commit message 有意义
- [ ] License 文件：MIT
```

### 技术博客（可选但加分）
```
写 1-2 篇技术文章发到掘金/知乎：
- 《从零搭建 Go 微服务的可观测性体系》
- 《用 Go + ClickHouse 构建实时行情分析管道》
```

## 晚间：4 周总复盘

### 知识清单自检
```
Week 1 · Go 核心：
□ 并发模型（Goroutine + Channel + Context）
□ 网络编程（Gin + gRPC）
□ 工程实践（测试 + lint + 项目结构）
□ 性能分析（pprof + benchmark）

Week 2 · 分布式中间件：
□ Redis（数据结构 + 分布式锁 + 集群）
□ PostgreSQL（索引 + 事务 + MVCC）
□ Kafka（分区 + 消费者组 + 消息语义）
□ ClickHouse（列式存储 + 物化视图）
□ 分布式理论（CAP + Raft + 一致性哈希）
□ etcd（服务发现 + Watch + Lease）

Week 3 · 可观测性 + DevOps：
□ Docker（多阶段构建 + Compose）
□ Kubernetes（Deployment + Service + HPA）
□ Prometheus + Grafana（指标 + PromQL + 看板）
□ OpenTelemetry + Jaeger（链路追踪）
□ Loki（日志体系）
□ CI/CD（GitHub Actions + ArgoCD）

Week 4 · 综合：
□ 综合项目完成并部署
□ 系统设计（行情推送 + 撮合引擎）
□ Go 八股 + 分布式八股
□ 简历 + GitHub 就绪
```

### 最后一句话
```
4 周时间不可能精通所有技术，但足够让你：
- 对每个技术都"用过"而不只是"听过"
- 有一个完整的项目可以在面试中深入讨论
- 具备快速学习和工程落地的能力

面试时最重要的不是你现在知道多少，
而是你能展示"我学得快、做得出、想得清"。
加油！
```
