# Week 2 · Day 3：Kafka 核心 + Go 实战

## 学习目标
掌握 Kafka 核心概念，能用 Go 构建消息生产-消费管道。

## 上午：理论学习（3.5h）

### 1. Kafka 架构
- **Broker**：Kafka 服务节点
- **Topic**：消息分类，类似数据库的表
- **Partition**：Topic 的分片，并行的基本单位
- **Replica**：副本，Leader 处理读写，Follower 同步数据
- **Consumer Group**：消费者组，一个分区只被组内一个消费者消费
- **Offset**：消费者在分区中的位置

### 2. 为什么 Kafka 快
- 顺序写磁盘：追加写 log segment，利用 OS page cache
- 零拷贝：sendfile 系统调用，不经过用户空间
- 批量发送 + 压缩：减少网络 IO
- 分区并行：多个分区可以被多个消费者同时消费

### 3. 消息语义
- **At Most Once**：消费后立即提交 offset，可能丢消息
- **At Least Once**：处理后再提交 offset，可能重复
- **Exactly Once**：事务性生产 + 幂等消费者（最难实现）
- 幂等生产者：`enable.idempotence=true`

### 4. 分区策略
- Key 哈希：相同 key 进同一分区，保证同一 symbol 的行情有序
- Round-Robin：均匀分配
- 自定义 Partitioner

### 5. Go Kafka 客户端
- `confluent-kafka-go`：基于 librdkafka，性能最好
- `segmentio/kafka-go`：纯 Go 实现，更简单
- `IBM/sarama`：老牌库

## 下午：实战项目（4h）

### 项目：行情数据管道

```
架构：
[行情模拟器] → Kafka Topic: market_data → [行情处理器] → stdout + 统计

Part 1：行情模拟器（Producer）
- 模拟 10 个交易对（BTC/USD, ETH/USD, ...）
- 每 100ms 生成一条行情：{symbol, price, volume, timestamp}
- 用 symbol 作为 partition key，保证同一交易对有序
- JSON 序列化发送到 Kafka

Part 2：行情处理器（Consumer）
- 消费 market_data topic
- 对每个 symbol 计算：
  - 最新价格
  - 1 分钟 VWAP（成交量加权平均价）
  - 价格变动百分比
- 打印实时行情面板

Part 3：多消费者组
- group-1：实时行情展示（低延迟）
- group-2：行情归档（批量写入，每 1000 条刷一次）
验证两个 group 独立消费，互不影响。

要求：
1. 用 segmentio/kafka-go 库
2. Producer 配置 batch size 和 linger 时间
3. Consumer 手动管理 offset commit（处理完再提交）
4. 优雅关停：收到 SIGTERM 后，完成当前批次再退出
5. 用 Docker Compose 启动 Kafka + Zookeeper
```

### Docker Compose 参考
```yaml
version: '3'
services:
  zookeeper:
    image: confluentinc/cp-zookeeper:7.5.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
  kafka:
    image: confluentinc/cp-kafka:7.5.0
    depends_on: [zookeeper]
    ports: ["9092:9092"]
    environment:
      KAFKA_BROKER_ID: 1
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://localhost:9092
      KAFKA_NUM_PARTITIONS: 10
```

## 学习资源
- https://kafka.apache.org/documentation/
- https://github.com/segmentio/kafka-go
- 《Kafka: The Definitive Guide》第 1-4 章

## 晚间 LeetCode（Go 实现）
- [622. Design Circular Queue](https://leetcode.com/problems/design-circular-queue/) — 环形队列
- [346. Moving Average from Data Stream](https://leetcode.com/problems/moving-average-from-data-stream/) — 滑动窗口均值
