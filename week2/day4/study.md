# Week 2 · Day 4：ClickHouse + Go 实战

## 学习目标
掌握 ClickHouse 列式存储原理，能用 Go 构建行情分析管道。

## 上午：理论学习（3.5h）

### 1. 列式存储 vs 行式存储
- 行式（PostgreSQL）：一行数据连续存储，适合 OLTP（增删改查单条）
- 列式（ClickHouse）：一列数据连续存储，适合 OLAP（聚合分析）
- 列式优势：压缩率高（同类型数据）、只读取查询涉及的列、SIMD 向量化

### 2. ClickHouse 核心概念
- **MergeTree 引擎**：ClickHouse 最核心的表引擎
  - 数据按 ORDER BY 排序存储
  - 后台异步 merge parts
  - 支持 TTL 自动删除过期数据
- **ReplacingMergeTree**：去重（按排序键）
- **AggregatingMergeTree**：预聚合
- **分区（PARTITION BY）**：按时间分区，加速范围查询

### 3. 物化视图（Materialized View）
- 插入时自动触发计算，类似 Kafka 的流处理
- 用于实时聚合：每秒/每分钟行情汇总
- 语法：`CREATE MATERIALIZED VIEW ... TO target_table AS SELECT ...`

### 4. 查询优化
- 主键索引：稀疏索引，每 8192 行一个索引标记
- 跳数索引（Skip Index）：minmax、set、bloom_filter
- `EXPLAIN` 查看查询计划
- 避免 JOIN（ClickHouse 不擅长），用 Denormalization

### 5. Go ClickHouse 客户端
- `clickhouse-go` v2：官方驱动，支持原生协议
- 批量插入：`PrepareBatch` + `Append`，性能关键

## 下午：实战项目（4h）

### 项目：行情数据仓库

```
建表：

-- 原始行情（tick 级）
CREATE TABLE market_ticks (
    symbol      LowCardinality(String),
    price       Float64,
    volume      Float64,
    timestamp   DateTime64(3)
) ENGINE = MergeTree()
PARTITION BY toYYYYMMDD(timestamp)
ORDER BY (symbol, timestamp)
TTL timestamp + INTERVAL 30 DAY;

-- 1 分钟 K 线（物化视图自动聚合）
CREATE TABLE kline_1m (
    symbol      LowCardinality(String),
    open        AggregateFunction(argMin, Float64, DateTime64(3)),
    high        AggregateFunction(max, Float64),
    low         AggregateFunction(min, Float64),
    close       AggregateFunction(argMax, Float64, DateTime64(3)),
    volume      AggregateFunction(sum, Float64),
    minute      DateTime
) ENGINE = AggregatingMergeTree()
PARTITION BY toYYYYMMDD(minute)
ORDER BY (symbol, minute);

CREATE MATERIALIZED VIEW kline_1m_mv TO kline_1m AS
SELECT
    symbol,
    argMinState(price, timestamp) AS open,
    maxState(price) AS high,
    minState(price) AS low,
    argMaxState(price, timestamp) AS close,
    sumState(volume) AS volume,
    toStartOfMinute(timestamp) AS minute
FROM market_ticks
GROUP BY symbol, minute;

Go 服务功能：
1. BatchWriter：从 Kafka 消费行情，每 5000 条或每 2 秒批量写入 market_ticks
2. 查询 API：
   GET /api/v1/kline?symbol=BTC/USD&interval=1m&from=...&to=...
   GET /api/v1/ticks?symbol=BTC/USD&limit=100
   GET /api/v1/stats?symbol=BTC/USD  (最高、最低、成交量、VWAP)

要求：
1. 批量写入用 PrepareBatch，测试 10 万条写入性能
2. 查询加 LowCardinality 和分区裁剪
3. 用 EXPLAIN 验证查询走了分区裁剪
4. 用 Docker 启动 ClickHouse
```

### Docker 启动
```bash
docker run -d --name clickhouse \
  -p 8123:8123 -p 9000:9000 \
  clickhouse/clickhouse-server:latest
```

### 扩展练习：性能对比
```
同样 100 万条行情数据：
1. 写入 PostgreSQL vs ClickHouse 耗时对比
2. 聚合查询（按 symbol 统计 OHLCV）速度对比
3. ClickHouse 压缩率是多少？（查看 system.parts 表）
```

## 学习资源
- https://clickhouse.com/docs/en/intro
- https://github.com/ClickHouse/clickhouse-go
- https://clickhouse.com/docs/en/engines/table-engines/mergetree-family/

## 晚间 LeetCode（Go 实现）
- [1286. Iterator for Combination](https://leetcode.com/problems/iterator-for-combination/) — 迭代器模式
- [981. Time Based Key-Value Store](https://leetcode.com/problems/time-based-key-value-store/) — 时序数据查询
