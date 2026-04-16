# Week 4 · Day 2：综合项目——核心业务逻辑实现

## 学习目标
实现三个核心微服务的业务逻辑。

## 全天：项目开发（8h）

### Step 1：MarketData Service（2.5h）

```
实现行情服务的完整功能：

1. 行情模拟器（simulator）
   - 为 10 个交易对生成模拟行情
   - 用几何布朗运动（GBM）模拟价格随机游走
   - 每 100ms 一条 tick，发送到 Kafka topic: market_ticks
   func simulatePrice(lastPrice float64) float64 {
       drift := 0.0001
       volatility := 0.02
       dt := 0.1
       return lastPrice * (1 + drift*dt + volatility*math.Sqrt(dt)*rand.NormFloat64())
   }

2. 行情处理器
   - 消费 Kafka，批量写入 ClickHouse（每 5000 条或 2 秒）
   - 更新 Redis：最新价、24h 最高最低、成交量
   - HASH key: market:{symbol} → {price, high_24h, low_24h, volume_24h}

3. gRPC 服务实现
   - GetLatestPrice：从 Redis 读取
   - SubscribeTicks：Server Streaming，实时推送 Kafka 消息
   - GetKline：从 ClickHouse 物化视图查询
```

### Step 2：Order Service（2.5h）

```
实现订单服务的完整功能：

1. 订单创建
   - 验证参数（symbol 存在、price > 0、quantity > 0）
   - 写入 PostgreSQL
   - 发送 Kafka 事件：order_created
   - 更新 Redis 缓存

2. 简易撮合引擎
   - 消费 market_ticks，匹配 pending 的限价单
   - 买单：market_price <= order_price 时成交
   - 卖单：market_price >= order_price 时成交
   - 成交后：更新 orders 表 + 插入 trades 表（事务）
   - 发送 Kafka 事件：order_filled

3. 订单查询
   - GetOrder：先查 Redis 缓存，miss 后查 PostgreSQL
   - ListOrders：支持 symbol、status、时间范围筛选 + 分页
```

### Step 3：Strategy Service（2h）

```
实现策略服务和回测引擎：

1. 策略管理
   - CreateStrategy：保存策略参数到 PostgreSQL
   - 内置 2 个简单策略：
     a. 双均线策略：短期均线上穿长期均线买入，下穿卖出
     b. 价格突破策略：价格突破 N 日高点买入，跌破 N 日低点卖出

2. 回测引擎
   func (e *BacktestEngine) Run(ctx context.Context, req BacktestReq) (*BacktestResult, error) {
       // 1. 从 ClickHouse 加载历史行情
       ticks := e.marketRepo.GetTicks(ctx, req.Symbol, req.StartDate, req.EndDate)
       // 2. 初始化账户：初始资金、持仓
       account := NewAccount(req.InitialCapital)
       // 3. 逐 tick 回放，策略生成信号 → 模拟下单
       for _, tick := range ticks {
           signal := strategy.OnTick(tick)
           if signal != nil {
               account.Execute(signal, tick.Price)
           }
       }
       // 4. 计算绩效指标
       return account.CalcMetrics(), nil
   }

3. 绩效指标
   - 总收益率（Total Return）
   - 夏普比率（Sharpe Ratio）
   - 最大回撤（Max Drawdown）
   - 胜率（Win Rate）
   - 总交易次数
```

### Step 4：API Gateway（1h）

```
Gin 路由汇总（连接 3 个 gRPC 服务）：

/api/v1/market/
  GET  /price/:symbol         → MarketDataService.GetLatestPrice
  GET  /kline                 → MarketDataService.GetKline
  WS   /ws/ticks/:symbol     → MarketDataService.SubscribeTicks (WebSocket 转发)

/api/v1/orders/
  POST /                      → OrderService.PlaceOrder
  GET  /                      → OrderService.ListOrders
  GET  /:id                   → OrderService.GetOrder
  DELETE /:id                 → OrderService.CancelOrder

/api/v1/strategy/
  POST /                      → StrategyService.CreateStrategy
  POST /:id/backtest          → StrategyService.RunBacktest
  GET  /:id/backtest/:rid     → StrategyService.GetBacktestResult

通过 etcd 发现后端 gRPC 服务地址。
```

## 今日交付
- [ ] MarketData Service 完整运行（模拟器 → Kafka → ClickHouse + Redis）
- [ ] Order Service 完整运行（CRUD + 简易撮合）
- [ ] Strategy Service 完整运行（双均线策略 + 回测引擎）
- [ ] API Gateway 路由注册完成，能调通所有后端服务
- [ ] 端到端测试：创建策略 → 运行回测 → 查看结果
