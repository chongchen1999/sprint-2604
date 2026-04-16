# Week 4 · Day 6：中间件八股 + 可观测性八股

## 学习目标
系统梳理中间件和可观测性面试高频问题。

## 上午：中间件八股（4h）

### 1. Kafka 为什么快？
```
四个关键设计：
1. 顺序写：追加写 log segment，利用磁盘顺序 IO（600MB/s vs 随机 100KB/s）
2. Page Cache：写入不直接落盘，利用 OS 文件缓存
3. 零拷贝：sendfile() 系统调用，数据从磁盘 → 网卡，不经过用户空间
4. 批量 + 压缩：多条消息合并发送，减少网络往返

面试追问：
Q: Kafka 如何保证消息不丢？
A: Producer: acks=all（所有 ISR 确认）
   Broker: replication.factor >= 3, min.insync.replicas >= 2
   Consumer: 手动提交 offset，处理完再 commit

Q: Kafka 如何保证有序？
A: 单分区内有序。同一 key 的消息发送到同一分区。
   跨分区不保证顺序。

Q: Consumer Group Rebalance 什么时候发生？
A: 成员加入/离开、topic 分区数变化、心跳超时
```

### 2. Redis 高频问题
```
Q: Redis 为什么这么快？
A: 1. 纯内存操作
   2. 单线程避免锁竞争（6.0+ IO 多线程，命令执行仍单线程）
   3. IO 多路复用（epoll）
   4. 高效数据结构（SDS、ziplist、skiplist）

Q: Redis 缓存穿透/击穿/雪崩？
A: 穿透：查询不存在的 key → 布隆过滤器 / 缓存空值
   击穿：热点 key 过期 → singleflight / 互斥锁重建
   雪崩：大量 key 同时过期 → 随机 TTL / 永不过期 + 异步更新

Q: Redis 和 Memcached 区别？
A: Redis：数据结构丰富、持久化、集群、pub/sub
   Memcached：纯 KV、多线程、无持久化、更简单

Q: Redis 大 key 怎么处理？
A: 拆分（Hash 拆成多个小 Hash）、异步删除（UNLINK）、lazy-free
```

### 3. PostgreSQL vs MySQL
```
Q: 为什么选 PostgreSQL？
A: 1. MVCC 实现更优（MySQL 用 undo log 回滚，PG 用 tuple 版本）
   2. JSONB 支持（NoSQL 能力）
   3. 丰富的索引类型（BRIN 适合时序、GIN 适合全文搜索）
   4. 扩展性（PostGIS、TimescaleDB）
   5. 标准 SQL 支持更完整

Q: PostgreSQL 的 MVCC 原理？
A: 每行有 xmin（创建事务 ID）和 xmax（删除事务 ID）
   读事务根据快照判断行是否可见
   UPDATE = 标记旧行删除 + 插入新行
   VACUUM 回收死行
```

### 4. ClickHouse 高频问题
```
Q: ClickHouse 为什么适合 OLAP？
A: 1. 列式存储：只读需要的列，压缩率高
   2. 向量化执行：SIMD 批量处理
   3. MergeTree：后台 merge 优化读性能
   4. 近似计算：HyperLogLog、quantile 等

Q: ClickHouse 的局限性？
A: 1. 不支持事务
   2. 不擅长高并发点查
   3. UPDATE/DELETE 很重（异步 mutation）
   4. JOIN 性能差
```

## 下午：可观测性八股（4h）

### 1. Metrics vs Logs vs Traces
```
         Metrics          Logs            Traces
粒度     聚合数值         事件级别         请求级别
存储     时序数据库       日志系统         追踪系统
成本     低              高               中
场景     监控告警        调试排障         性能分析

协作方式：
Metrics 告诉你"出问题了"（错误率上升）
Traces 告诉你"哪条链路有问题"
Logs 告诉你"具体报了什么错"
```

### 2. Prometheus 高频问题
```
Q: Prometheus 的 Pull vs Push 模型？
A: Pull：Prometheus 主动拉取，天然支持服务发现，挂了就不拉
   Push：被监控方主动上报，适合短生命周期任务（用 Pushgateway）

Q: Counter vs Gauge vs Histogram？
A: Counter：只增不减，用 rate() 计算速率（QPS、错误数）
   Gauge：可增可减，直接取值（温度、队列长度）
   Histogram：分布统计，用 histogram_quantile 计算分位数

Q: 如何计算 P99 延迟？
A: histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

Q: Prometheus 存储原理？
A: TSDB：按 2 小时一个 block，WAL 保证写入不丢
   压缩：delta-of-delta 时间戳、XOR 浮点压缩
```

### 3. OpenTelemetry 高频问题
```
Q: OpenTelemetry 解决什么问题？
A: 统一 Traces/Metrics/Logs 的采集标准（合并了 OpenTracing + OpenCensus）
   厂商无关：同一 SDK 导出到 Jaeger/Zipkin/Datadog 等

Q: Trace Context 如何跨服务传播？
A: W3C TraceContext 标准：
   HTTP: traceparent header (version-traceId-spanId-flags)
   gRPC: metadata
   Kafka: message headers

Q: 采样策略？
A: AlwaysSample：全采集（测试环境）
   TraceIDRatioBased：按比例采样（如 10%）
   ParentBased：跟随父 Span 的决策
   生产建议：ParentBased + 低比例（1-10%）+ 错误全采集
```

### 4. SRE 四大黄金信号
```
1. Latency：区分成功和失败请求的延迟
2. Traffic：QPS / RPM
3. Errors：错误率（5xx / total）
4. Saturation：资源使用率（CPU > 80% 告警）

RED 方法（微服务）：Rate、Errors、Duration
USE 方法（基础设施）：Utilization、Saturation、Errors
```

## 晚间：模拟面试
```
限时 2 分钟回答：
- Kafka 为什么快？
- Redis 缓存击穿怎么解决？
- Prometheus Counter 和 Gauge 的区别？
- OpenTelemetry Trace 如何跨服务传播？
- SRE 四大黄金信号是什么？
```
