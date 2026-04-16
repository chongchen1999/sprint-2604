# Week 2 · Day 2：PostgreSQL + Go 实战

## 学习目标
掌握 PostgreSQL 核心概念和性能优化，能用 Go 构建数据库驱动的服务。

## 上午：理论学习（3.5h）

### 1. PostgreSQL 架构
- 进程模型：Postmaster → Backend Process（每连接一个进程）
- 共享内存：shared_buffers、WAL buffers
- WAL（Write-Ahead Log）：保证崩溃恢复，先写日志再写数据页

### 2. 索引
- **B-Tree**：默认索引，适合等值/范围查询
- **Hash**：仅等值查询
- **GIN**：倒排索引，适合全文搜索、JSONB
- **BRIN**：块范围索引，适合时序数据（行情数据场景）
- 复合索引：列顺序影响查询，最左前缀原则
- `EXPLAIN ANALYZE`：查看执行计划，识别 Seq Scan / Index Scan

### 3. 事务与隔离级别
- ACID 四大特性
- 隔离级别：Read Uncommitted → Read Committed → Repeatable Read → Serializable
- PostgreSQL 默认：Read Committed
- MVCC：每行有 xmin/xmax，通过事务快照判断可见性
- 死锁检测：PostgreSQL 自动检测并回滚一个事务

### 4. 连接池
- 为什么需要：PostgreSQL 每连接一个进程，创建成本高
- PgBouncer：外部连接池，Transaction pooling 模式
- Go 内置：`sql.DB` 的 MaxOpenConns / MaxIdleConns / ConnMaxLifetime

### 5. Go 数据库工具
- `database/sql` + `pgx`：原生驱动
- `sqlx`：struct 映射增强
- `GORM`：ORM（了解即可，面试更看重原生 SQL 能力）
- 数据库迁移：`golang-migrate`

## 下午：实战项目（4h）

### 项目：交易订单数据库服务

```
设计表结构：

CREATE TABLE orders (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    symbol      VARCHAR(20) NOT NULL,
    side        VARCHAR(4) NOT NULL CHECK (side IN ('buy', 'sell')),
    price       DECIMAL(20, 8) NOT NULL,
    quantity    DECIMAL(20, 8) NOT NULL,
    filled_qty  DECIMAL(20, 8) DEFAULT 0,
    status      VARCHAR(20) DEFAULT 'pending',
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_orders_symbol ON orders(symbol);
CREATE INDEX idx_orders_status ON orders(status);
CREATE INDEX idx_orders_created ON orders(created_at);

-- 交易记录表
CREATE TABLE trades (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id    UUID REFERENCES orders(id),
    price       DECIMAL(20, 8) NOT NULL,
    quantity    DECIMAL(20, 8) NOT NULL,
    fee         DECIMAL(20, 8) DEFAULT 0,
    traded_at   TIMESTAMPTZ DEFAULT NOW()
);

用 Go + pgx 实现 Repository 层：

type OrderRepo interface {
    Create(ctx context.Context, order *Order) error
    GetByID(ctx context.Context, id string) (*Order, error)
    List(ctx context.Context, filter OrderFilter) ([]*Order, error)
    UpdateStatus(ctx context.Context, id, status string) error
    FillOrder(ctx context.Context, orderID string, qty, price decimal.Decimal) error
}

要求：
1. FillOrder 用事务：更新 orders.filled_qty + 插入 trades 记录
2. 乐观锁：UPDATE orders SET ... WHERE id = $1 AND version = $2
3. List 支持分页：LIMIT + OFFSET，返回总数
4. 用 EXPLAIN ANALYZE 验证查询走索引
5. 编写测试：用 Docker 启动 PostgreSQL，TestMain 中初始化表结构
6. 用 golang-migrate 管理建表 SQL
```

### 扩展练习：性能测试
```
插入 100 万条订单数据，测试：
1. 单条插入 vs COPY 批量插入的速度对比
2. 有索引 vs 无索引的查询速度对比
3. 不同隔离级别下并发更新同一订单的行为
记录每组测试的耗时。
```

## 学习资源
- https://www.postgresql.org/docs/current/tutorial.html
- https://github.com/jackc/pgx
- https://use-the-index-luke.com/（索引优化经典）

## 晚间 LeetCode（Go 实现）
- [178. Rank Scores](https://leetcode.com/problems/rank-scores/) — SQL 练习
- [185. Department Top Three Salaries](https://leetcode.com/problems/department-top-three-salaries/) — 窗口函数
