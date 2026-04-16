# Week 4 · Day 1：综合项目——迷你量化回测平台（架构设计）

## 学习目标
完成综合项目的架构设计、Proto 定义和项目脚手架搭建。

## 全天：项目开发（8h）

### 项目背景
将前 3 周学到的所有技术整合到一个「迷你量化交易回测平台」中。这是你面试时展示的核心项目。

### 架构设计

```
                          ┌─────────────────┐
                          │  REST API (Gin)  │ ← 外部接入
                          │  :8080           │
                          └───────┬─────────┘
                                  │ gRPC
                    ┌─────────────┼─────────────┐
                    ▼             ▼              ▼
            ┌──────────┐  ┌──────────┐  ┌──────────────┐
            │ Strategy  │  │  Order   │  │  MarketData  │
            │ Service   │  │ Service  │  │  Service     │
            │ :9001     │  │ :9002    │  │  :9003       │
            └──────┬───┘  └────┬─────┘  └──────┬───────┘
                   │           │               │
                   └─────┬─────┘               │
                         ▼                     ▼
                   ┌──────────┐         ┌──────────┐
                   │PostgreSQL│         │ClickHouse│
                   │ (orders) │         │ (ticks)  │
                   └──────────┘         └──────────┘
                         │
              ┌──────────┼──────────┐
              ▼          ▼          ▼
         ┌────────┐ ┌────────┐ ┌────────┐
         │ Redis  │ │ Kafka  │ │  etcd  │
         │(cache) │ │(events)│ │(config)│
         └────────┘ └────────┘ └────────┘
```

### Step 1：项目初始化（1h）
```
mkdir quant-platform && cd quant-platform
go mod init github.com/<your-name>/quant-platform

目录结构：
quant-platform/
├── cmd/
│   ├── gateway/main.go           # API Gateway (Gin)
│   ├── strategy-svc/main.go      # Strategy Service (gRPC)
│   ├── order-svc/main.go         # Order Service (gRPC)
│   ├── market-svc/main.go        # MarketData Service (gRPC)
│   └── simulator/main.go         # Market Data Simulator
├── internal/
│   ├── gateway/                   # HTTP handlers, routing
│   ├── strategy/                  # Strategy engine logic
│   ├── order/                     # Order management
│   ├── market/                    # Market data processing
│   ├── pkg/
│   │   ├── logger/               # zerolog wrapper
│   │   ├── tracer/               # OTel wrapper
│   │   ├── metrics/              # Prometheus wrapper
│   │   └── middleware/           # common middleware
│   └── config/                    # configuration
├── api/
│   └── proto/
│       ├── strategy/v1/strategy.proto
│       ├── order/v1/order.proto
│       └── market/v1/market.proto
├── deploy/
│   ├── docker-compose.yml
│   ├── Dockerfile.*
│   └── k8s/
├── .github/workflows/ci.yml
├── Makefile
└── README.md
```

### Step 2：Proto 定义（2h）
```protobuf
// api/proto/market/v1/market.proto
service MarketDataService {
    rpc GetLatestPrice(GetPriceReq) returns (PriceResp);
    rpc SubscribeTicks(SubscribeReq) returns (stream Tick);
    rpc GetKline(KlineReq) returns (KlineResp);
}

// api/proto/order/v1/order.proto
service OrderService {
    rpc PlaceOrder(PlaceOrderReq) returns (OrderResp);
    rpc CancelOrder(CancelOrderReq) returns (OrderResp);
    rpc GetOrder(GetOrderReq) returns (OrderResp);
    rpc ListOrders(ListOrdersReq) returns (ListOrdersResp);
}

// api/proto/strategy/v1/strategy.proto
service StrategyService {
    rpc CreateStrategy(CreateStrategyReq) returns (StrategyResp);
    rpc RunBacktest(BacktestReq) returns (BacktestResp);
    rpc GetBacktestResult(GetResultReq) returns (BacktestResult);
}
```

### Step 3：公共组件（2h）
```
实现 internal/pkg/ 下的公共组件：
1. logger/：zerolog 封装，带 trace_id 注入
2. tracer/：OTel 初始化，一行代码接入
3. metrics/：Prometheus 注册器，HTTP/gRPC 通用指标
4. middleware/：Gin（RequestID, Logger, Metrics, Auth）
              gRPC（Logging, Metrics, Auth Interceptor）
```

### Step 4：数据库 Schema + Migration（1.5h）
```sql
-- PostgreSQL
CREATE TABLE strategies (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL,
    params      JSONB NOT NULL,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE orders ( ... );  -- 复用 Week 2 Day 2 的设计
CREATE TABLE trades ( ... );

CREATE TABLE backtest_results (
    id              UUID PRIMARY KEY,
    strategy_id     UUID REFERENCES strategies(id),
    start_date      DATE NOT NULL,
    end_date        DATE NOT NULL,
    total_return    DECIMAL(20,8),
    sharpe_ratio    DECIMAL(10,4),
    max_drawdown    DECIMAL(10,4),
    total_trades    INT,
    win_rate        DECIMAL(5,4),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- ClickHouse
CREATE TABLE market_ticks ( ... );  -- 复用 Week 2 Day 4
CREATE TABLE kline_1m ( ... );
```

### Step 5：Docker Compose + Makefile（1.5h）
```
完善 docker-compose.yml（复用 Week 3 Day 1）
完善 Makefile：
  make proto    — 编译 protobuf
  make build    — 编译所有服务
  make test     — 运行测试
  make lint     — 代码检查
  make docker   — 构建 Docker 镜像
  make up       — docker-compose up
  make down     — docker-compose down
```

## 今日交付
- [ ] 项目目录结构完整
- [ ] 3 个 Proto 文件定义完成并编译通过
- [ ] 公共组件（logger、tracer、metrics）可用
- [ ] 数据库 migration 文件就绪
- [ ] docker-compose up 基础设施正常启动
- [ ] Makefile 所有 target 可执行
