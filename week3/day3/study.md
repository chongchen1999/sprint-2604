# Week 3 · Day 3：Prometheus + Grafana 监控

## 学习目标
掌握指标采集和监控看板搭建，能为 Go 服务构建完整的监控体系。

## 上午：理论学习（3.5h）

### 1. 监控三大支柱
- **Metrics**：数值指标，可聚合（Prometheus）
- **Logs**：事件日志，不可聚合（Day 5 详解）
- **Traces**：请求链路，跨服务追踪（Day 4 详解）

### 2. Prometheus 架构
- **Pull 模型**：Prometheus 主动拉取目标的 /metrics 端点
- **Time Series DB**：按时间序列存储指标
- **Service Discovery**：K8s、Consul、etcd、DNS
- **AlertManager**：告警路由、分组、去重、静默

### 3. 指标类型
- **Counter**：只增不减（请求总数、错误总数）
- **Gauge**：可增可减（当前连接数、队列长度）
- **Histogram**：分布统计（请求延迟分布，含分位数）
- **Summary**：类似 Histogram，客户端计算分位数

### 4. PromQL
```
# 请求 QPS
rate(http_requests_total[5m])

# P99 延迟
histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m]))

# 错误率
rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m])

# 按 handler 分组的 QPS
sum by(handler) (rate(http_requests_total[5m]))
```

### 5. Grafana
- 数据源配置：Prometheus、ClickHouse、PostgreSQL
- Dashboard 设计：变量、面板、告警、模板
- 四大黄金信号（Google SRE）：
  - **延迟（Latency）**：请求耗时
  - **流量（Traffic）**：QPS
  - **错误（Errors）**：错误率
  - **饱和度（Saturation）**：CPU/内存使用率

## 下午：实战项目（4h）

### 项目：交易系统监控看板

```
Part 1：Go 服务埋点

用 prometheus/client_golang 库为 API Server 添加指标：

var (
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total HTTP requests",
        },
        []string{"method", "path", "status"},
    )
    httpRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name:    "http_request_duration_seconds",
            Help:    "HTTP request latency",
            Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
        },
        []string{"method", "path"},
    )
    activeConnections = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "active_connections",
            Help: "Number of active connections",
        },
    )
    orderProcessed = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "orders_processed_total",
            Help: "Total orders processed",
        },
        []string{"symbol", "side", "status"},
    )
)

实现 Gin 中间件自动记录每个请求的指标。
暴露 /metrics 端点。

Part 2：Prometheus 配置

prometheus.yml:
scrape_configs:
  - job_name: 'api-server'
    scrape_interval: 5s
    static_targets:
      targets: ['api-server:8080']
  - job_name: 'grpc-server'
    scrape_interval: 5s
    static_targets:
      targets: ['grpc-server:9090']

Part 3：Grafana Dashboard

创建 Trading System Dashboard，包含以下面板：

Row 1 - 概览：
- QPS（折线图）
- P50 / P95 / P99 延迟（折线图）
- 错误率（单值 + 阈值颜色）
- 活跃连接数（仪表盘）

Row 2 - 业务指标：
- 订单创建速率 by symbol（堆叠柱状图）
- 买/卖比例（饼图）
- 订单状态分布（柱状图）

Row 3 - 系统资源：
- CPU 使用率（折线图）
- 内存使用率（折线图）
- Goroutine 数量（折线图）
- GC 暂停时间（折线图）

Part 4：告警规则

alerting_rules.yml:
- alert: HighErrorRate
  expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.05
  for: 2m
  labels: { severity: critical }
  annotations: { summary: "Error rate > 5%" }

- alert: HighLatency
  expr: histogram_quantile(0.99, rate(http_request_duration_seconds_bucket[5m])) > 0.5
  for: 5m
  labels: { severity: warning }
  annotations: { summary: "P99 latency > 500ms" }

要求：
1. docker-compose 加入 prometheus + grafana
2. Grafana Dashboard 导出为 JSON，放入项目
3. 用压测工具（hey/wrk）对 API 打流量，验证看板数据
4. 截图保存到 docs/ 目录
```

## 学习资源
- https://prometheus.io/docs/introduction/overview/
- https://grafana.com/docs/grafana/latest/
- https://pkg.go.dev/github.com/prometheus/client_golang

## 晚间 LeetCode（Go 实现）
- [362. Design Hit Counter](https://leetcode.com/problems/design-hit-counter/) — 计数器（类似 Counter 指标）
- [239. Sliding Window Maximum](https://leetcode.com/problems/sliding-window-maximum/) — 滑动窗口（类似 rate 函数）
