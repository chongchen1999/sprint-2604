# Week 1 · Day 4：gRPC + Protobuf

## 学习目标
掌握 gRPC 服务开发，理解 Protobuf 序列化，能实现流式通信。

## 上午：理论学习（3.5h）

### 1. Protobuf 基础
- `.proto` 文件语法：message、enum、oneof、repeated、map
- 数据类型：int32/int64/float/double/string/bytes/bool
- 字段编号：1-15 用 1 字节编码（高频字段用小编号）
- 序列化原理：Varint 编码、wire type
- `protoc` 编译器 + `protoc-gen-go` / `protoc-gen-go-grpc`

### 2. gRPC 四种通信模式
- **Unary**：一请求一响应（最常见，类似 REST）
- **Server Streaming**：一请求多响应（行情推送场景）
- **Client Streaming**：多请求一响应（批量上传场景）
- **Bidirectional Streaming**：双向流（实时交易对话场景）

### 3. gRPC 进阶
- Metadata：类似 HTTP header，传递认证信息、请求 ID
- Interceptor（拦截器）：Unary / Stream 两种，实现日志、认证、限流
- Error Handling：`status.Error(codes.NotFound, "...")`，标准错误码
- Deadline / Timeout：客户端设置超时，服务端检查 `ctx.Err()`

### 4. gRPC vs REST
- 性能：Protobuf 二进制 vs JSON 文本，gRPC 快 2-10x
- 强类型：proto 定义即文档，自动生成代码
- 流式支持：REST 无原生支持
- 生态：REST 更通用，gRPC 更适合内部服务通信

## 下午：实战项目（4h）

### 项目：行情推送 + 订单服务（gRPC）

```
设计两个 gRPC 服务：MarketData 和 OrderService。

proto 定义：

// market.proto
service MarketDataService {
    rpc GetPrice(PriceRequest) returns (PriceResponse);                    // Unary
    rpc SubscribePrice(PriceRequest) returns (stream PriceUpdate);         // Server Streaming
    rpc BatchGetPrices(stream PriceRequest) returns (PriceList);           // Client Streaming
}

message PriceRequest { string symbol = 1; }
message PriceResponse { string symbol = 1; double price = 2; int64 timestamp = 3; }
message PriceUpdate { string symbol = 1; double price = 2; double change = 3; int64 timestamp = 4; }
message PriceList { repeated PriceResponse prices = 1; }

// order.proto
service OrderService {
    rpc PlaceOrder(PlaceOrderRequest) returns (OrderResponse);
    rpc GetOrder(GetOrderRequest) returns (OrderResponse);
    rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse);
}

要求：
1. 实现 MarketDataService 的所有 3 个方法
   - SubscribePrice 模拟每 500ms 推送一次价格变动
2. 实现 OrderService 的 3 个方法
3. 编写 2 个 Interceptor：
   - LoggingInterceptor：记录方法名、耗时、错误码
   - AuthInterceptor：从 metadata 读取 token 校验
4. 客户端代码：订阅 BTC/ETH 行情，收到信号后自动下单
5. 正确处理 context 取消和 deadline
```

### 扩展练习：gRPC Gateway
```
用 grpc-gateway 为 OrderService 生成 REST 接口，
使得同一套 proto 定义既支持 gRPC 调用又支持 HTTP/JSON 调用。
```

## 学习资源
- https://grpc.io/docs/languages/go/quickstart/
- https://protobuf.dev/programming-guides/proto3/
- https://github.com/grpc/grpc-go/tree/master/examples

## 晚间 LeetCode（Go 实现）
- [297. Serialize and Deserialize Binary Tree](https://leetcode.com/problems/serialize-and-deserialize-binary-tree/) — 序列化思维
- [341. Flatten Nested List Iterator](https://leetcode.com/problems/flatten-nested-list-iterator/) — 流式迭代
