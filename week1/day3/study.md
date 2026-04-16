# Week 1 · Day 3：Go 网络编程 + Gin 框架

## 学习目标
掌握 Go HTTP 编程和 Gin 框架，能独立搭建 RESTful API。

## 上午：理论学习（3.5h）

### 1. net/http 标准库
- `http.ListenAndServe` 底层：监听 → Accept → 每个连接起一个 goroutine
- `http.Handler` 接口：`ServeHTTP(w ResponseWriter, r *Request)`
- `http.ServeMux`：路由多路复用器
- `http.Client`：连接池、超时配置、Transport 定制

### 2. Gin 框架核心
- 路由注册：`GET/POST/PUT/DELETE`，路由分组 `Group`
- 参数绑定：Path 参数、Query 参数、JSON Body（`ShouldBindJSON`）
- 响应：`c.JSON`、`c.String`、状态码
- 路由树：Radix Tree 实现，高性能路由匹配

### 3. 中间件机制
- 中间件签名：`func(c *gin.Context)`
- `c.Next()` 执行后续 handler，`c.Abort()` 终止链
- 常用中间件：Logger、Recovery、CORS、Auth
- 中间件执行顺序：洋葱模型

### 4. 请求验证
- struct tag：`binding:"required"`、`binding:"min=1,max=100"`
- 自定义验证器
- 统一错误响应格式

### 5. 优雅关停
- `signal.Notify` 监听 SIGTERM/SIGINT
- `http.Server.Shutdown(ctx)` 优雅关闭
- 等待处理中的请求完成

## 下午：实战项目（4h）

### 项目：交易订单管理 API

```
用 Gin 搭建一个完整的 RESTful API，管理交易订单。

数据模型：
type Order struct {
    ID        string    `json:"id"`
    Symbol    string    `json:"symbol" binding:"required"`
    Side      string    `json:"side" binding:"required,oneof=buy sell"`
    Price     float64   `json:"price" binding:"required,gt=0"`
    Quantity  float64   `json:"quantity" binding:"required,gt=0"`
    Status    string    `json:"status"`
    CreatedAt time.Time `json:"created_at"`
}

API 路由：
POST   /api/v1/orders          — 创建订单
GET    /api/v1/orders          — 查询订单列表（支持 ?symbol=&status= 筛选）
GET    /api/v1/orders/:id      — 查询单个订单
PUT    /api/v1/orders/:id      — 修改订单（仅 pending 状态可改）
DELETE /api/v1/orders/:id      — 取消订单

要求：
1. 用 sync.Map 或 map+RWMutex 做内存存储（暂不用数据库）
2. 统一响应格式：{"code": 0, "message": "ok", "data": ...}
3. 实现 3 个中间件：
   - RequestID：给每个请求加 X-Request-ID header
   - Logger：记录请求方法、路径、状态码、耗时
   - Auth：从 header 读取 API-Key，校验是否有效
4. 参数校验失败返回 400 + 详细错误信息
5. 实现优雅关停
6. 用 Go 的 httptest 包写至少 5 个测试用例
```

### 扩展练习：HTTP Client
```
写一个 HTTP 客户端，调用上面的 API：
- 创建 10 个随机订单
- 查询全部订单
- 按 symbol 筛选
- 取消其中 3 个
配置连接池大小和超时，打印每个请求的耗时。
```

## 学习资源
- https://gin-gonic.com/docs/
- https://pkg.go.dev/net/http
- https://gobyexample.com/http-servers

## 晚间 LeetCode（Go 实现）
- [146. LRU Cache](https://leetcode.com/problems/lru-cache/) — HashMap + 双向链表
- [208. Implement Trie](https://leetcode.com/problems/implement-trie-prefix-tree/) — 理解 Gin 路由树原理
