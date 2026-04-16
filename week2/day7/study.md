# Week 2 · Day 7：复盘 + 串联迷你交易数据管道

## 学习目标
将 D1-D6 的所有组件串联为一个完整的迷你交易数据管道。

## 上午：知识复盘（3h）

### 自测题（闭卷）

**Redis：**
1. Redis 5 种数据结构分别适合什么场景？
2. 分布式锁的实现流程？为什么解锁要用 Lua 脚本？
3. Redis Cluster 的分片原理？MOVED 和 ASK 重定向的区别？

**PostgreSQL：**
4. MVCC 如何实现事务隔离？xmin/xmax 的作用？
5. B-Tree 索引和 BRIN 索引分别适合什么查询？
6. 为什么需要连接池？PgBouncer 的 Transaction Pooling 模式怎么工作？

**Kafka：**
7. Kafka 为什么快？列出 3 个关键设计。
8. Consumer Group 的再平衡（Rebalance）什么时候触发？
9. At Least Once 语义如何保证？如何做到幂等消费？

**ClickHouse：**
10. 列式存储 vs 行式存储的性能差异体现在哪？
11. MergeTree 的 ORDER BY 和 PRIMARY KEY 的关系？
12. 物化视图的触发时机？

**分布式理论：**
13. CAP 三者不可兼得，为什么？举一个 CP 系统和一个 AP 系统的例子。
14. Raft Leader 选举的流程？投票的两个条件？
15. 一致性哈希如何解决节点增减时的数据迁移问题？

## 下午：综合项目——迷你交易数据管道（5h）

### 整体架构
```
[行情模拟器]
    │
    ▼ (Kafka: market_data)
    │
[行情处理器] ──→ ClickHouse (历史行情)
    │
    ├──→ Redis (实时缓存：最新价、Top 排名)
    │
    ├──→ PostgreSQL (交易订单)
    │
    └──→ etcd (服务注册 + 动态配置)
```

### 串联步骤

```
Step 1：Docker Compose 启动所有基础设施
编写 docker-compose.yml 包含：
- Kafka + Zookeeper
- Redis
- PostgreSQL
- ClickHouse
- etcd
一键 docker-compose up -d

Step 2：行情模拟器（Producer）
- 从 Day 3 的 Kafka Producer 代码复用
- 10 个交易对，每 100ms 一条行情

Step 3：行情处理器（Consumer）
- 消费 Kafka 行情
- 批量写入 ClickHouse（Day 4 的 BatchWriter）
- 更新 Redis 最新价格和排行榜（Day 1 的 ZSet）
- 达到触发条件时创建订单写入 PostgreSQL（Day 2 的 OrderRepo）

Step 4：API 服务
- 复用 Day 3 的 Gin API + gRPC 服务
- 通过 etcd 注册服务（Day 6 的 Registry）
- API 路由：
  GET /api/v1/market/price/:symbol    — 从 Redis 读最新价
  GET /api/v1/market/kline            — 从 ClickHouse 查 K 线
  GET /api/v1/orders                  — 从 PostgreSQL 查订单
  GET /api/v1/leaderboard/top/10      — 从 Redis 读排行榜

Step 5：端到端测试
- 启动所有服务
- 行情模拟器运行 1 分钟
- 通过 API 验证：
  - 最新价格实时更新
  - K 线数据正确
  - 订单已创建
  - 排行榜有数据
```

### 交付物
- [ ] `docker-compose.yml`：一键启动所有基础设施
- [ ] 项目代码整理，目录结构清晰
- [ ] README 更新：架构图 + 如何运行
- [ ] 推送到 GitHub

## 晚间：Week 2 总结
```
写一页纸总结：
- 每个中间件的核心设计思想（一句话）
- 这周遇到的最大坑和解决方案
- 数据管道的吞吐量测试结果
- Week 3 预习：安装 Minikube、Prometheus
```
