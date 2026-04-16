# Week 3 · Day 5：结构化日志 + Loki

## 学习目标
掌握生产级日志体系，能搭建日志采集、查询、告警全链路。

## 上午：理论学习（3.5h）

### 1. 日志 vs Metrics vs Traces
- **Logs**：事件级别，最详细，存储成本最高
- **Metrics**：聚合数值，存储成本低，适合监控和告警
- **Traces**：请求级别，串联多个服务
- 三者配合：Metrics 发现异常 → Traces 定位服务 → Logs 看详情

### 2. 结构化日志
- 非结构化：`log.Println("order created: 12345")`（无法查询）
- 结构化 JSON：`{"level":"info","msg":"order created","order_id":"12345","ts":"..."}`
- 优势：可机器解析、可索引查询、可聚合分析

### 3. Go 日志库对比
- **log/slog**（Go 1.21+）：标准库结构化日志
- **zerolog**：零分配，性能最好
- **zap**（Uber）：高性能，生态最好
- 推荐 zerolog 或 zap，面试时 slog 也要了解

### 4. 日志级别与规范
- **DEBUG**：开发调试，生产环境关闭
- **INFO**：正常业务事件（订单创建、用户登录）
- **WARN**：异常但可恢复（重试成功、降级）
- **ERROR**：错误需要关注（DB 连接失败、外部服务超时）
- **FATAL**：致命错误，进程退出
- 日志规范：必须带 trace_id、request_id、user_id（可查询）

### 5. Loki + Grafana
- Loki：日志聚合系统，Prometheus 的日志版
- 不索引日志内容，只索引标签（label）→ 低存储成本
- LogQL 查询：类似 PromQL
  ```
  {app="api-server"} |= "error"
  {app="api-server"} | json | status >= 500
  rate({app="api-server"} |= "error" [5m])
  ```
- Promtail / Alloy：日志采集 agent

## 下午：实战项目（4h）

### 项目：日志体系搭建

```
Part 1：Go 服务接入 zerolog

配置：
logger := zerolog.New(os.Stdout).With().
    Str("service", "api-server").
    Timestamp().
    Caller().
    Logger()

Gin 中间件记录请求日志：
{
    "level": "info",
    "service": "api-server",
    "method": "POST",
    "path": "/api/v1/orders",
    "status": 201,
    "latency_ms": 12.5,
    "trace_id": "abc123",
    "request_id": "req-456",
    "client_ip": "10.0.0.1",
    "time": "2024-01-01T00:00:00Z"
}

关键业务日志：
logger.Info().
    Str("order_id", order.ID).
    Str("symbol", order.Symbol).
    Float64("price", order.Price).
    Msg("order created")

错误日志带堆栈：
logger.Error().
    Err(err).
    Str("order_id", id).
    Stack().
    Msg("failed to create order")

Part 2：Loki + Promtail 部署

docker-compose 加入：
  loki:
    image: grafana/loki:2.9.0
    ports: ["3100:3100"]

  promtail:
    image: grafana/promtail:2.9.0
    volumes:
      - /var/log:/var/log
      - ./promtail-config.yml:/etc/promtail/config.yml
    command: -config.file=/etc/promtail/config.yml

promtail-config.yml:
scrape_configs:
  - job_name: containers
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
    relabel_configs:
      - source_labels: ['__meta_docker_container_name']
        target_label: 'container'

Part 3：Grafana 日志面板

在 Grafana 中添加 Loki 数据源，创建面板：
- 实时日志流（按服务筛选）
- 错误日志统计（rate of ERROR logs per 5m）
- 日志量趋势（按 level 分组）

Part 4：日志告警

LogQL 告警规则：
- 5 分钟内 ERROR 日志超过 10 条 → 触发告警
- 出现 "panic" 关键字 → 立即告警

Part 5：关联 Trace ID

在日志面板中点击 trace_id，直接跳转到 Jaeger 查看对应 Trace。
配置 Grafana Loki → Jaeger 数据源关联。

要求：
1. 所有 Go 服务输出 JSON 结构化日志
2. 每条日志包含 trace_id 和 request_id
3. Loki 能查询到所有服务的日志
4. Grafana 看板可按服务、级别、关键字筛选日志
5. 配置至少 2 条日志告警规则
```

## 学习资源
- https://grafana.com/docs/loki/latest/
- https://github.com/rs/zerolog
- https://grafana.com/docs/loki/latest/logql/

## 晚间 LeetCode（Go 实现）
- [588. Design In-Memory File System](https://leetcode.com/problems/design-in-memory-file-system/) — 类似日志存储结构
- [642. Design Search Autocomplete System](https://leetcode.com/problems/design-search-autocomplete-system/) — 日志查询
