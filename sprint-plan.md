# Alpha 后端&架构工程师 · 4 周冲刺计划

> 目标：从编程基础出发，4 周内建立起匹配 JD 核心要求的技术能力与项目经验。
> 节奏：每天 6-8 小时，上午学 + 下午练 + 晚上总结复盘。

---

## Week 1：Golang 核心 + 工程基础

**目标：精通 Go 语言，能独立写出生产级代码。**

| 天 | 上午（理论） | 下午（实战） |
|---|---|---|
| D1 | Go 语法速通：类型系统、struct、interface、error handling | 刷 20 道 Go 语法练习题 |
| D2 | Goroutine + Channel 深度理解，select/context/sync 包 | 实现一个并发爬虫（限流 + 超时控制） |
| D3 | Go 网络编程：net/http、Gin 框架、中间件机制 | 用 Gin 搭建一个 RESTful API（CRUD + 中间件链） |
| D4 | gRPC + Protobuf：服务定义、流式传输、拦截器 | 实现一个 gRPC 行情推送服务（server streaming） |
| D5 | Go 工程实践：项目结构、依赖管理、单元测试、linter | 重构前几天代码，补测试，跑 golangci-lint |
| D6 | Go 性能：pprof、race detector、内存模型 | 用 pprof 分析并优化爬虫/API 的性能瓶颈 |
| D7 | 复盘 + 查漏补缺 | 整理笔记，将所有项目推到 GitHub |

**关键产出：** GitHub 上有 3 个可运行的 Go 项目（并发爬虫、REST API、gRPC 服务）

**学习资源：**
- 《The Go Programming Language》前 8 章
- https://go.dev/tour
- https://gobyexample.com
- https://grpc.io/docs/languages/go/quickstart/

---

## Week 2：分布式中间件 + 数据库

**目标：能用 Go 对接主流中间件，理解分布式核心概念。**

| 天 | 上午（理论） | 下午（实战） |
|---|---|---|
| D1 | Redis 核心：数据结构、持久化、集群模式、分布式锁 | Go + Redis：实现一个分布式限流器（令牌桶） |
| D2 | PostgreSQL：索引优化、事务隔离级别、MVCC | Go + PostgreSQL：设计交易订单表，写 CRUD + 事务处理 |
| D3 | Kafka 核心：分区、副本、消费者组、Exactly-Once 语义 | Go + Kafka：实现行情数据的生产-消费管道 |
| D4 | ClickHouse：列式存储原理、MergeTree 引擎、物化视图 | 将 Kafka 行情数据写入 ClickHouse，用 SQL 做聚合分析 |
| D5 | 分布式理论：CAP 定理、Raft 共识算法、一致性哈希 | 用 Go 实现一个简化版 Raft Leader 选举 |
| D6 | etcd：分布式协调、Watch 机制、服务注册发现 | Go + etcd：实现一个服务注册发现的 demo |
| D7 | 复盘 + 整合 | 将 D1-D6 的组件串联成一个"迷你交易数据管道" |

**关键产出：** 一个完整的迷你交易数据管道项目（Kafka 接收 → Go 处理 → ClickHouse 存储 → Redis 缓存热数据）

**学习资源：**
- 《Designing Data-Intensive Applications》(DERTA) 第 5-9 章
- Kafka 官方文档 Quickstart
- https://raft.github.io（Raft 可视化）

---

## Week 3：可观察性 + 容器化 + CI/CD

**目标：能搭建完整的可观察性体系，掌握 Docker + K8s 部署。**

| 天 | 上午（理论） | 下午（实战） |
|---|---|---|
| D1 | Docker 核心：镜像构建、多阶段构建、网络模式、Compose | 将 Week 2 的项目全部容器化，写 docker-compose.yml |
| D2 | Kubernetes 核心：Pod、Deployment、Service、ConfigMap、HPA | 用 Minikube 部署 Week 2 的服务，配置滚动更新 |
| D3 | Prometheus + Grafana：指标采集、PromQL、Dashboard 设计 | 给 Go 服务埋点（QPS、延迟、错误率），搭建 Grafana 看板 |
| D4 | OpenTelemetry：分布式链路追踪原理、Span、Trace 传播 | Go 服务接入 OpenTelemetry → Jaeger，实现全链路追踪 |
| D5 | 日志体系：结构化日志（zerolog/zap）、ELK/Loki 架构 | 接入 Loki + Grafana，实现日志查询和告警规则 |
| D6 | CI/CD：GitHub Actions 流水线、ArgoCD GitOps 部署 | 配置完整的 CI 流水线：lint → test → build → push image |
| D7 | 复盘 + 整合 | 确保 Week 2 项目完整具备：容器化 + K8s 部署 + 监控 + 追踪 + 日志 + CI |

**关键产出：** Week 2 的项目升级为具备完整可观察性体系的 K8s 部署方案，附 Grafana Dashboard 截图

**学习资源：**
- https://kubernetes.io/docs/tutorials/
- https://opentelemetry.io/docs/languages/go/getting-started/
- https://prometheus.io/docs/introduction/overview/

---

## Week 4：综合项目 + 面试准备

**目标：产出一个可展示的完整项目，准备技术面试。**

| 天 | 上午 | 下午 |
|---|---|---|
| D1-D3 | **综合项目开发** | 同左 |
| D4 | 系统设计面试题：设计一个实时行情推送系统 | 设计一个订单撮合引擎（高并发、低延迟） |
| D5 | Go 八股：GMP 调度模型、GC 原理、Channel 底层、sync.Map | 分布式八股：Raft、分布式事务、分布式锁、一致性哈希 |
| D6 | 中间件八股：Kafka 为什么快、Redis 数据结构、ClickHouse 优势 | 可观察性八股：Metrics vs Logs vs Traces、采样策略 |
| D7 | 模拟面试 + 项目复盘 | 整理简历、GitHub 项目 README、技术博客 |

**D1-D3 综合项目：「迷你量化交易回测平台」**

```
架构：
[行情数据] → Kafka → [Go 策略引擎] → [交易信号]
                          ↓
                    PostgreSQL (订单)
                    ClickHouse (行情历史)
                    Redis (实时状态缓存)
                          ↓
              Prometheus + Grafana (监控)
              OpenTelemetry + Jaeger (追踪)
              Loki (日志)
                          ↓
              Docker + K8s + GitHub Actions (部署)
```

功能：
- REST API 上传策略参数，gRPC 内部服务通信
- Kafka 接收模拟行情，Go 引擎计算交易信号
- 订单数据写 PostgreSQL，行情写 ClickHouse，实时状态存 Redis
- 完整可观察性：Grafana 看板展示策略收益曲线 + 系统指标

**关键产出：** GitHub 上一个完整的、有 README、有架构图、有监控截图的综合项目

---

## 每日节奏模板

```
08:00 - 08:30  复习昨天笔记
08:30 - 12:00  理论学习（看文档/书/视频）
12:00 - 13:00  午休
13:00 - 17:30  动手实战（写代码、调试、部署）
17:30 - 18:00  提交代码到 GitHub
19:00 - 20:30  晚间复盘 + 补充笔记
20:30 - 21:30  刷 1-2 道 LeetCode（中等难度，Go 实现）
```

---

## 核心书单（按优先级）

1. 《The Go Programming Language》— Go 语言圣经
2. 《Designing Data-Intensive Applications》— 分布式系统必读
3. 《Kubernetes in Action》— K8s 实战
4. 《Site Reliability Engineering》(Google SRE) — 可观察性与可靠性

---

## 自检清单（面试前过一遍）

- [ ] 能不看文档写出 Go 并发程序（goroutine + channel + context）
- [ ] 能画出 Kafka 分区和消费者组的关系
- [ ] 能解释 Raft 选举流程和日志复制
- [ ] 能用 PromQL 写出 P99 延迟查询
- [ ] 能说清楚 OpenTelemetry Trace 在多服务间如何传播
- [ ] 能手画综合项目的架构图并讲清每个组件的选型理由
- [ ] GitHub 上有 ≥3 个可运行的 Go 项目
