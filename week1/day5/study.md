# Week 1 · Day 5：Go 工程实践

## 学习目标
掌握生产级 Go 项目的工程规范，能写出可维护的代码。

## 上午：理论学习（3.5h）

### 1. 项目结构
- Standard Go Project Layout（参考 golang-standards/project-layout）
  ```
  /cmd/server/main.go    — 入口
  /internal/             — 私有包（外部不可导入）
  /pkg/                  — 可复用公共包
  /api/                  — proto/OpenAPI 定义
  /configs/              — 配置文件
  /scripts/              — 构建脚本
  ```
- internal 包的访问控制机制
- 包设计原则：低耦合、高内聚、避免循环依赖

### 2. 依赖管理
- `go mod init` / `go mod tidy` / `go mod vendor`
- `go.sum` 的作用：依赖完整性校验
- 私有模块：`GOPRIVATE` 配置
- 版本选择：Minimum Version Selection（MVS）

### 3. 单元测试
- `testing` 包：`Test*`、`Benchmark*`、`Example*`
- Table-Driven Tests：用 `[]struct{name, input, want}` 组织用例
- `testify`：assert / require / mock / suite
- 覆盖率：`go test -cover -coverprofile=coverage.out`
- `httptest`：HTTP handler 测试
- `-race`：竞态检测

### 4. Linter + 代码质量
- `golangci-lint`：集成 50+ linter
- 常见 lint 规则：errcheck、govet、staticcheck、ineffassign
- `.golangci.yml` 配置文件

### 5. Makefile
- 常用 target：build、test、lint、proto、docker
- 版本信息注入：`-ldflags "-X main.version=..."`

## 下午：实战练习（4h）

### 练习：重构 Day 1-4 的代码

```
将前 4 天写的代码重构为一个规范的 Go 项目。

目录结构：
trading-demo/
├── cmd/
│   ├── api-server/main.go        # Day 3 的 Gin API
│   ├── grpc-server/main.go       # Day 4 的 gRPC 服务
│   └── crawler/main.go           # Day 2 的并发爬虫
├── internal/
│   ├── model/order.go            # 订单模型
│   ├── handler/order_handler.go  # HTTP handler
│   ├── service/order_service.go  # 业务逻辑
│   └── middleware/               # 中间件
├── pkg/
│   ├── response/response.go      # 统一响应
│   └── collection/stack.go       # Day 1 的泛型集合
├── api/
│   └── proto/                    # gRPC proto 文件
├── Makefile
├── go.mod
├── .golangci.yml
└── README.md

要求：
1. 用 go mod 管理依赖
2. 拆分 model / handler / service 三层
3. 为每个 service 方法编写 Table-Driven Test
4. 至少实现 15 个测试用例，覆盖率 > 70%
5. 配置 golangci-lint，确保 0 warning
6. 写 Makefile：make build / make test / make lint
7. 写 README.md：项目介绍、如何运行、API 文档
```

### 检查清单
- [ ] `go vet ./...` 无报错
- [ ] `golangci-lint run` 无 warning
- [ ] `go test -race ./...` 全部通过
- [ ] `go test -cover ./...` 覆盖率 > 70%
- [ ] `make build` 可以编译出二进制

## 学习资源
- https://github.com/golang-standards/project-layout
- https://go.dev/doc/effective_go
- https://github.com/stretchr/testify
- https://golangci-lint.run/

## 晚间 LeetCode（Go 实现）
- [155. Min Stack](https://leetcode.com/problems/min-stack/) — 测试你 Day 1 的 Stack 实现
- [232. Implement Queue using Stacks](https://leetcode.com/problems/implement-queue-using-stacks/) — 数据结构组合
