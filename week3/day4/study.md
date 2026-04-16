# Week 3 · Day 4：OpenTelemetry + Jaeger 链路追踪

## 学习目标
掌握分布式链路追踪原理，能在 Go 微服务中接入 OpenTelemetry。

## 上午：理论学习（3.5h）

### 1. 为什么需要链路追踪
- 微服务架构下，一个请求跨越多个服务
- 出问题时需要定位：是哪个服务慢了？哪个调用失败了？
- Metrics 告诉你"出了问题"，Traces 告诉你"问题在哪"

### 2. 核心概念
- **Trace**：一个请求的完整调用链
- **Span**：Trace 中的一个操作单元（一次 HTTP 调用、一次 DB 查询）
- **SpanContext**：Trace ID + Span ID + 采样标记，跨进程传播
- **Baggage**：跨服务传递的业务数据（如 user_id）
- 父子关系：Span 之间形成树状结构

### 3. OpenTelemetry（OTel）
- 统一标准：合并了 OpenTracing 和 OpenCensus
- 三大信号：Traces + Metrics + Logs（统一 SDK）
- **Tracer Provider**：创建 Tracer
- **Exporter**：导出数据到后端（Jaeger、Zipkin、OTLP）
- **Propagator**：跨服务传播 context（W3C TraceContext）
- **Sampler**：采样策略（Always、RateBased、Parent-Based）

### 4. Context 传播机制
```
Service A (HTTP) → Service B (gRPC) → Service C (DB)
    │                  │                  │
    Span-1             Span-2             Span-3
    TraceID: abc       TraceID: abc       TraceID: abc
    SpanID: 001        SpanID: 002        SpanID: 003
    ParentID: -        ParentID: 001      ParentID: 002
```
- HTTP：通过 `traceparent` header 传播
- gRPC：通过 metadata 传播
- Kafka：通过 message header 传播

### 5. Jaeger
- 分布式追踪后端，支持 OTLP 协议
- UI 功能：服务依赖图、Trace 时间线、Span 详情
- 存储：内存（测试）、Elasticsearch、Cassandra

## 下午：实战项目（4h）

### 项目：全链路追踪接入

```
为交易系统接入 OpenTelemetry，实现请求从 API 到数据库的全链路追踪。

调用链：
HTTP Request → Gin API → gRPC OrderService → PostgreSQL
                  │                              │
                  ├→ Redis Cache                  │
                  │                              │
                  └→ Kafka Produce               │
                                                 ▼
                                           ClickHouse

Step 1：初始化 OTel SDK
func initTracer() (*sdktrace.TracerProvider, error) {
    exporter, _ := otlptracegrpc.New(ctx,
        otlptracegrpc.WithEndpoint("jaeger:4317"),
        otlptracegrpc.WithInsecure(),
    )
    tp := sdktrace.NewTracerProvider(
        sdktrace.WithBatcher(exporter),
        sdktrace.WithResource(resource.NewWithAttributes(
            semconv.SchemaURL,
            semconv.ServiceName("api-server"),
        )),
        sdktrace.WithSampler(sdktrace.AlwaysSample()),
    )
    otel.SetTracerProvider(tp)
    otel.SetTextMapPropagator(propagation.TraceContext{})
    return tp, nil
}

Step 2：Gin 中间件
用 otelgin 自动为每个 HTTP 请求创建 Span。

Step 3：gRPC 拦截器
用 otelgrpc 自动为 gRPC 调用创建 Span，传播 TraceContext。

Step 4：数据库追踪
用 otelsql 或手动创建 Span 包裹 DB 查询：
    ctx, span := tracer.Start(ctx, "db.query.orders",
        trace.WithAttributes(
            attribute.String("db.system", "postgresql"),
            attribute.String("db.statement", query),
        ),
    )
    defer span.End()

Step 5：Redis 追踪
redis-go 支持 hook，注入 OTel tracing。

Step 6：Kafka 追踪
在 Producer 中注入 trace context 到 message header，
Consumer 中提取并继续追踪链。

要求：
1. docker-compose 加入 Jaeger（all-in-one 镜像）
2. 在 Jaeger UI 中能看到完整的调用链
3. 每个 Span 有语义属性（http.method, db.statement, rpc.service）
4. 能通过 Trace ID 串联一个请求的所有操作
5. 加入 Span Events 记录关键业务事件（order_created, price_updated）
```

### Docker 启动 Jaeger
```bash
docker run -d --name jaeger \
  -p 16686:16686 \
  -p 4317:4317 \
  jaegertracing/all-in-one:latest
```

### 验证
```bash
# 发起请求
curl -v http://localhost:8080/api/v1/orders

# 打开 Jaeger UI
open http://localhost:16686

# 选择 api-server 服务，查看最近的 Trace
# 验证 Span 树：HTTP → gRPC → DB + Redis + Kafka
```

## 学习资源
- https://opentelemetry.io/docs/languages/go/getting-started/
- https://www.jaegertracing.io/docs/
- https://opentelemetry.io/docs/concepts/signals/traces/

## 晚间 LeetCode（Go 实现）
- [582. Kill Process](https://leetcode.com/problems/kill-process/) — 树状结构（类比 Span 树）
- [1443. Minimum Time to Collect All Apples in a Tree](https://leetcode.com/problems/minimum-time-to-collect-all-apples-in-a-tree/) — 树遍历
