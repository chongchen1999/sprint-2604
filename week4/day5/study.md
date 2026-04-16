# Week 4 · Day 5：Go 八股 + 分布式八股

## 学习目标
系统梳理面试高频知识点，做到每个问题 2 分钟内清晰回答。

## 上午：Go 八股（4h）

### 1. GMP 调度模型
```
G（Goroutine）：用户态协程，初始栈 2KB，可动态增长
M（Machine）：OS 线程，默认最大 10000
P（Processor）：逻辑处理器，数量 = GOMAXPROCS（默认 CPU 核心数）

调度流程：
- P 维护本地队列（runq），优先从本地取 G
- 本地队列空 → work stealing：从其他 P 偷一半
- 全局队列：每 61 次调度检查一次
- 网络/系统调用：M 阻塞时，P 会绑定新 M 继续运行

抢占：
- Go 1.14+：基于信号的异步抢占（SIGURG）
- 之前：只在函数调用时检查抢占标记
```

### 2. GC 垃圾回收
```
三色标记法 + 混合写屏障：
- 白色：未扫描（可能是垃圾）
- 灰色：已扫描但子对象未扫描
- 黑色：已扫描且子对象已扫描

流程：
1. STW：开启写屏障
2. 并发标记：GC goroutine 和用户 goroutine 并行
3. STW：关闭写屏障，清扫
4. 并发清扫：回收白色对象

触发条件：
- 堆增长到 GOGC 阈值（默认 100%，即翻倍）
- 2 分钟未触发
- 手动 runtime.GC()

优化手段：
- 减少堆分配：栈分配、sync.Pool、预分配
- 调整 GOGC：设大减少 GC 频率（牺牲内存）
- GOMEMLIMIT（Go 1.19+）：设置内存上限
```

### 3. Channel 底层
```
type hchan struct {
    qcount   uint   // 元素个数
    dataqsiz uint   // 环形缓冲区大小
    buf      unsafe.Pointer // 环形缓冲区
    sendx    uint   // 发送索引
    recvx    uint   // 接收索引
    recvq    waitq  // 等待接收的 goroutine 队列
    sendq    waitq  // 等待发送的 goroutine 队列
    lock     mutex  // 互斥锁
}

发送流程：
1. 有等待接收者 → 直接拷贝到接收者栈（无需进 buf）
2. buf 未满 → 写入 buf
3. buf 已满 → 发送者挂起到 sendq

关闭 channel：唤醒所有等待者，接收者收到零值
```

### 4. Map 底层
```
底层：哈希表 + 桶（bucket）
每个 bucket 存 8 个 KV + overflow 指针
扩容：负载因子 > 6.5 或 overflow 桶过多
渐进式扩容：每次操作搬迁 1-2 个桶

为什么并发不安全：
- 没有内置锁
- 并发写触发 fatal error（不是 panic）
解决：sync.Mutex / sync.RWMutex / sync.Map
```

### 5. Interface 底层
```
eface（空接口）：{_type, data}
iface（非空接口）：{tab, data}
tab = {inter(接口类型), _type(实际类型), fun[](方法表)}

nil 接口 vs nil 值接口：
var e error                    // eface{nil, nil} == nil ✓
var e error = (*MyError)(nil)  // iface{tab, nil} != nil ✗
```

### 6. sync.Map 适用场景
```
适用：读多写少、key 基本稳定
不适用：频繁增删 key
原理：read map（无锁读）+ dirty map（加锁写）+ amended 标记
```

## 下午：分布式八股（4h）

### 1. Raft 详解
```
面试必答要点：
- 选举：随机超时 → 投票 → 多数票当选
- 日志复制：Leader 追加 → 多数确认 → commit
- 安全性：日志至少和自己一样新才投票
- 脑裂：任期号（term）保证旧 Leader 无法提交

与 Paxos 的区别：
- Raft 强 Leader，更易理解和实现
- Paxos 更通用，无 Leader 约束
```

### 2. 分布式事务
```
2PC：
- Phase 1：协调者问所有参与者 "能提交吗？"
- Phase 2：所有 yes → commit，任何 no → rollback
- 缺点：协调者单点、阻塞

Saga：
- 每步操作有对应的补偿操作
- 失败时反向执行补偿
- 适合长事务、跨服务

TCC：
- Try：预留资源（冻结库存）
- Confirm：确认提交
- Cancel：释放资源
- 适合强一致性要求
```

### 3. 分布式锁对比
```
Redis 分布式锁：
- SET key val NX EX 30
- Lua 脚本原子解锁
- 缺点：主从切换可能丢锁

etcd 分布式锁：
- 基于 Lease + Revision
- Raft 保证强一致性
- 更安全，但性能略低

ZooKeeper 分布式锁：
- 临时有序节点
- Watch 前一个节点的删除事件
```

### 4. 一致性哈希
```
解决问题：节点增减时最小化数据迁移
哈希环：node 和 key 都映射到环上，key 归属顺时针第一个 node
虚拟节点：每个物理节点映射 100-200 个虚拟节点，均衡负载
迁移量：增加 1 个节点，平均只迁移 1/N 的数据
```

## 晚间：模拟面试
```
对着录音或找朋友模拟，每题限时 2 分钟：
- 讲解 GMP 模型
- Channel 的发送流程
- Raft 选举过程
- 设计一个分布式锁
```
