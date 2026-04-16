# Week 4 · Day 3：综合项目——可观测性接入 + 文档 + 部署

## 学习目标
完成综合项目的可观测性接入、K8s 部署、CI/CD、文档编写。

## 全天：项目开发（8h）

### Step 1：可观测性接入（3h）

```
1. Metrics（Prometheus）
   每个服务暴露 /metrics，包含：
   - grpc_server_handled_total（gRPC 请求计数）
   - grpc_server_handling_seconds（gRPC 延迟直方图）
   - http_requests_total / http_request_duration_seconds（HTTP 指标）
   - orders_created_total{symbol, side}（业务指标）
   - backtest_duration_seconds（回测耗时）
   - market_ticks_processed_total（行情处理量）
   - kafka_consumer_lag（消费延迟）

2. Traces（OpenTelemetry → Jaeger）
   完整调用链：
   HTTP Request → Gin → gRPC → DB/Redis/Kafka
   每个 Span 带语义属性。

3. Logs（zerolog → Loki）
   所有日志带 trace_id、service_name。
   关键业务日志：order_created, order_filled, backtest_completed。

4. Grafana Dashboard
   创建 "Quant Platform" Dashboard：
   Row 1：系统概览（QPS、P99、错误率、活跃连接）
   Row 2：业务指标（订单量、成交量、回测次数）
   Row 3：行情处理（Kafka 消费速率、ClickHouse 写入速率）
   Row 4：资源监控（CPU、内存、Goroutine、GC）
   导出为 JSON 放入 deploy/grafana/dashboards/
```

### Step 2：K8s 部署 + CI/CD（2h）

```
1. K8s 资源文件
   deploy/k8s/ 下为每个服务编写 Deployment + Service。
   复用 Week 3 Day 2 的模板，加入 HPA。

2. GitHub Actions
   复用 Week 3 Day 6 的流水线。
   确保 lint → test → build → push image 全部通过。

3. ArgoCD Application（可选）
```

### Step 3：测试（1.5h）

```
1. 单元测试
   - Strategy 策略逻辑测试（给定行情序列，验证信号）
   - Order 撮合逻辑测试
   - 覆盖率目标 > 60%

2. 集成测试
   - TestMain 启动 Docker 容器（PostgreSQL、Redis、ClickHouse）
   - 测试完整流程：创建订单 → 模拟行情 → 撮合成交

3. 端到端验证脚本
   scripts/e2e-test.sh:
   # 启动服务
   docker-compose up -d
   sleep 10
   # 创建策略
   curl -X POST localhost:8080/api/v1/strategy -d '{"name":"sma_cross","params":{"short":5,"long":20}}'
   # 运行回测
   curl -X POST localhost:8080/api/v1/strategy/{id}/backtest -d '{"symbol":"BTC-USD","start":"2024-01-01","end":"2024-06-01","capital":100000}'
   # 查看结果
   curl localhost:8080/api/v1/strategy/{id}/backtest/{rid}
   # 创建实时订单
   curl -X POST localhost:8080/api/v1/orders -d '{"symbol":"BTC-USD","side":"buy","price":50000,"quantity":0.1}'
   # 查看订单
   curl localhost:8080/api/v1/orders
```

### Step 4：README + 文档（1.5h）

```
README.md 结构：

# Quant Platform — 迷你量化交易回测平台

## 架构
[粘贴 ASCII 架构图]

## 技术栈
- 语言：Go 1.22
- 通信：gRPC + Gin REST
- 数据库：PostgreSQL（订单）、ClickHouse（行情）、Redis（缓存）
- 消息队列：Kafka
- 服务发现：etcd
- 可观测性：Prometheus + Grafana + OpenTelemetry + Jaeger + Loki
- 部署：Docker + Kubernetes + GitHub Actions

## Quick Start
docker-compose up -d
curl http://localhost:8080/api/v1/market/price/BTC-USD

## API 文档
[列出所有 API 端点，含请求/响应示例]

## 监控
[Grafana Dashboard 截图]

## 链路追踪
[Jaeger Trace 截图]

## 项目结构
[目录树说明]

## 回测示例
[回测结果截图或表格]

docs/ 目录：
├── architecture.md     # 详细架构文档
├── api.md              # API 文档
├── screenshots/        # 监控、追踪、日志截图
│   ├── grafana-dashboard.png
│   ├── jaeger-trace.png
│   └── loki-logs.png
└── backtest-result.md  # 回测结果分析
```

## 今日交付
- [ ] 三大可观测性信号全部接入
- [ ] Grafana Dashboard 完整可用
- [ ] K8s 部署文件完整
- [ ] CI/CD 流水线通过
- [ ] 单元测试覆盖率 > 60%
- [ ] 端到端测试脚本可运行
- [ ] README 完整
- [ ] 代码 push 到 GitHub，仓库公开
