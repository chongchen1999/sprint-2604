# Week 2 · Day 1：Redis 核心 + Go 实战

## 学习目标
掌握 Redis 核心数据结构和集群模式，能用 Go 对接 Redis 实现分布式场景。

## 上午：理论学习（3.5h）

### 1. Redis 数据结构
- **String**：SET/GET/INCR，适合计数器、缓存
- **Hash**：HSET/HGET/HGETALL，适合对象存储
- **List**：LPUSH/RPOP/LRANGE，适合消息队列
- **Set**：SADD/SMEMBERS/SINTER，适合去重、标签
- **Sorted Set（ZSet）**：ZADD/ZRANGE/ZRANGEBYSCORE，适合排行榜、延时队列
- 底层编码：ziplist、skiplist、hashtable、intset

### 2. 持久化
- **RDB**：快照，fork 子进程，适合备份
- **AOF**：追加日志，每秒 fsync，数据更安全
- **混合持久化**：RDB + AOF

### 3. 集群模式
- **主从复制**：异步复制、全量同步 + 增量同步
- **Sentinel**：自动故障转移
- **Cluster**：16384 个 slot，hash slot 分片，客户端重定向（MOVED/ASK）

### 4. 分布式锁
- `SET key value NX EX 30`：原子加锁
- 解锁：Lua 脚本保证原子性（check-and-delete）
- Redlock 算法：多节点锁，争议与适用场景
- 常见坑：锁过期但业务未完成 → 看门狗续期

### 5. Go Redis 客户端
- `go-redis/redis` 库：连接池、Pipeline、Pub/Sub
- 连接池配置：PoolSize、MinIdleConns、DialTimeout

## 下午：实战项目（4h）

### 项目：分布式限流器 + 实时排行榜

#### Part 1：令牌桶限流器
```
用 Redis + Lua 实现分布式令牌桶限流：
- key: rate_limit:{client_id}
- 参数：桶容量 capacity、填充速率 rate（个/秒）
- Lua 脚本逻辑：
  1. 读取当前令牌数和上次填充时间
  2. 根据时间差补充令牌
  3. 如果令牌 > 0，扣减并允许通过
  4. 否则拒绝

用 Go 封装成中间件，接入 Day 3 的 Gin API：
- 每个 API-Key 限流 100 次/分钟
- 超限返回 429 Too Many Requests
```

#### Part 2：实时交易排行榜
```
用 Redis Sorted Set 实现：
- ZADD leaderboard {profit} {trader_id} — 更新收益
- ZREVRANGE leaderboard 0 9 WITHSCORES — Top 10
- ZRANK leaderboard {trader_id} — 查询排名

Go API：
POST /api/v1/leaderboard/update    — 更新交易员收益
GET  /api/v1/leaderboard/top/:n    — 查询 Top N
GET  /api/v1/leaderboard/rank/:id  — 查询某人排名

模拟 1000 个交易员，随机更新收益，压测 QPS。
```

#### Part 3：分布式锁
```
用 Redis 实现分布式锁，保护"扣减库存"操作：
- Lock(ctx, key, ttl) (unlock func(), err)
- 用 Lua 脚本实现原子解锁
- 编写并发测试：100 个 goroutine 抢锁，验证无超卖
```

## 学习资源
- https://redis.io/docs/data-types/
- https://redis.io/docs/manual/patterns/distributed-locks/
- https://github.com/redis/go-redis

## 晚间 LeetCode（Go 实现）
- [355. Design Twitter](https://leetcode.com/problems/design-twitter/) — 类似排行榜 + 时间线
- [380. Insert Delete GetRandom O(1)](https://leetcode.com/problems/insert-delete-getrandom-o1/) — 类似 Redis Set
