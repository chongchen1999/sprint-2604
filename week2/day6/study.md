# Week 2 · Day 6：etcd + 服务注册发现

## 学习目标
掌握 etcd 的分布式协调能力，能实现服务注册发现和配置中心。

## 上午：理论学习（3.5h）

### 1. etcd 核心概念
- 分布式 KV 存储，底层用 Raft 保证一致性
- 适用场景：服务发现、配置管理、分布式锁、Leader 选举
- 数据模型：扁平 KV，支持前缀查询（`/services/order/`）
- MVCC：每个 key 有 revision 历史，支持历史查询

### 2. Watch 机制
- 长连接监听 key 变化：PUT / DELETE 事件
- 基于 revision 的 Watch：从指定版本开始监听，不丢事件
- Compact：压缩历史版本释放空间

### 3. Lease（租约）
- 创建 Lease 指定 TTL
- Key 绑定 Lease：Lease 过期则 Key 自动删除
- KeepAlive：周期性续租
- 应用：服务健康检查（心跳）

### 4. 服务注册发现模式
```
注册：
  PUT /services/{name}/{instance_id} → {host, port, metadata}
  绑定 Lease（TTL=10s），后台 KeepAlive

发现：
  GET /services/{name}/ --prefix → 获取所有实例
  Watch /services/{name}/ --prefix → 实时感知上下线
```

### 5. 分布式锁（etcd 实现）
- `clientv3/concurrency` 包
- 基于 Lease + Revision 的锁
- 比 Redis 锁更安全：Raft 保证强一致性

## 下午：实战项目（4h）

### 项目：微服务注册发现框架

```
实现一个轻量级服务注册发现框架：

// 服务注册
type Registry struct {
    client  *clientv3.Client
    leaseID clientv3.LeaseID
}

func (r *Registry) Register(ctx context.Context, service ServiceInfo) error
func (r *Registry) Deregister(ctx context.Context, service ServiceInfo) error

// 服务发现
type Discovery struct {
    client   *clientv3.Client
    cache    map[string][]ServiceInfo  // 本地缓存
}

func (d *Discovery) GetInstances(serviceName string) []ServiceInfo
func (d *Discovery) Watch(serviceName string) <-chan []ServiceInfo

type ServiceInfo struct {
    Name     string
    ID       string
    Host     string
    Port     int
    Metadata map[string]string
}

集成测试：
1. 启动 3 个 order-service 实例，注册到 etcd
2. api-gateway 通过 Discovery 发现所有 order-service
3. 实现 Round-Robin 负载均衡，将请求分发到不同实例
4. Kill 一个实例，验证 10 秒后自动从列表移除
5. 新启动一个实例，验证被自动发现

和 Week 1 的 Gin API + gRPC 服务集成：
- Gin API Gateway → etcd 发现 → gRPC OrderService
- 实现健康检查端点 /health
```

### 扩展练习：配置中心
```
用 etcd 实现动态配置：
- PUT /configs/rate_limit → {"qps": 1000}
- Go 服务 Watch 配置变化，实时更新限流参数
- 无需重启服务即可生效
```

### Docker 启动 etcd
```bash
docker run -d --name etcd \
  -p 2379:2379 -p 2380:2380 \
  quay.io/coreos/etcd:v3.5.12 \
  etcd --advertise-client-urls http://0.0.0.0:2379 \
  --listen-client-urls http://0.0.0.0:2379
```

## 学习资源
- https://etcd.io/docs/v3.5/tutorials/
- https://pkg.go.dev/go.etcd.io/etcd/client/v3
- https://etcd.io/docs/v3.5/demo/

## 晚间 LeetCode（Go 实现）
- [352. Data Stream as Disjoint Intervals](https://leetcode.com/problems/data-stream-as-disjoint-intervals/) — 区间合并（类似 Lease 管理）
- [359. Logger Rate Limiter](https://leetcode.com/problems/logger-rate-limiter/) — 限流
