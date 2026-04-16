# Week 2 · Day 5：分布式系统理论 + Raft 实现

## 学习目标
理解分布式系统核心理论，能用 Go 实现简化版 Raft。

## 上午：理论学习（3.5h）

### 1. CAP 定理
- **Consistency**：所有节点看到相同数据
- **Availability**：每个请求都能收到响应
- **Partition Tolerance**：网络分区时系统仍能运作
- 网络分区不可避免，所以实际上是 CP 或 AP 的选择
- CP 系统：etcd、ZooKeeper、PostgreSQL（主从同步复制）
- AP 系统：Cassandra、DynamoDB、Redis Cluster

### 2. 一致性模型
- **强一致性**：读到最新写入（线性一致性 Linearizability）
- **最终一致性**：最终所有节点数据一致，但有窗口期
- **因果一致性**：有因果关系的操作保持顺序
- 顺序一致性 vs 线性一致性的区别

### 3. Raft 共识算法
- **Leader Election**：
  - 任期（Term）编号
  - 超时随机化：150-300ms
  - Follower → Candidate → Leader 状态转换
  - 投票规则：每个 term 只投一票，日志至少和自己一样新
- **Log Replication**：
  - Leader 接收客户端请求，追加到本地日志
  - 并行发送 AppendEntries RPC 到 Follower
  - 多数节点确认后 commit
- **Safety**：
  - 选举限制：只有拥有最新 committed log 的节点能当选
  - Leader Completeness：committed 的日志永远不会被覆盖

### 4. 一致性哈希
- 解决的问题：节点增减时最小化数据迁移
- 哈希环：将 key 和 node 都映射到 0~2^32 环上
- 虚拟节点：解决数据倾斜，每个物理节点映射多个虚拟节点
- 应用：Redis Cluster、负载均衡、分布式缓存

### 5. 分布式事务
- **2PC**：Prepare → Commit，协调者单点问题
- **3PC**：增加 PreCommit 阶段，减少阻塞
- **Saga**：每步有补偿操作，最终一致性
- **TCC**：Try-Confirm-Cancel，业务层面实现

## 下午：实战练习（4h）

### 练习 1：简化版 Raft Leader 选举
```
用 Go 实现 3 节点的 Raft Leader 选举：

type RaftNode struct {
    id          int
    term        int
    state       State  // Follower, Candidate, Leader
    votedFor    int
    peers       []string
    heartbeatCh chan struct{}
    voteCh      chan VoteResult
}

实现：
1. Follower 超时（随机 150-300ms）后发起选举
2. Candidate 向其他节点发送 RequestVote RPC
3. 收到多数票后成为 Leader
4. Leader 周期性发送心跳（50ms）维持领导权
5. 用 gRPC 或 HTTP 实现节点间通信

测试场景：
- 正常启动：3 个节点选出 1 个 Leader
- Leader 故障：kill Leader 后，剩余节点重新选举
- 网络分区：模拟 1 个节点断连，验证 2 节点仍能选出 Leader
```

### 练习 2：一致性哈希
```
实现一个带虚拟节点的一致性哈希环：

type ConsistentHash struct {
    ring     map[uint32]string  // hash -> node
    sorted   []uint32           // sorted hashes
    replicas int                // virtual nodes per real node
}

func (ch *ConsistentHash) Add(node string)
func (ch *ConsistentHash) Remove(node string)
func (ch *ConsistentHash) Get(key string) string

测试：
1. 3 个节点分配 10000 个 key，统计每个节点的 key 数量
2. 加一个节点后，统计多少 key 发生迁移
3. 虚拟节点数 50 vs 150 vs 500 的分布均匀度对比
```

### 练习 3：分布式 ID 生成器
```
实现 Snowflake 算法：
- 1 bit 符号位 + 41 bit 时间戳 + 10 bit 机器 ID + 12 bit 序列号
- 单机每毫秒可生成 4096 个 ID
- 全局唯一、趋势递增、可反解出时间和机器信息
```

## 学习资源
- https://raft.github.io（Raft 可视化动画）
- 《Designing Data-Intensive Applications》第 5, 8, 9 章
- https://raft.github.io/raft.pdf（Raft 论文）

## 晚间 LeetCode（Go 实现）
- [consistent hashing] 手写一致性哈希（非 LeetCode，自测）
- [706. Design HashMap](https://leetcode.com/problems/design-hashmap/) — 哈希表底层
