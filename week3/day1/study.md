# Week 3 · Day 1：Docker 核心 + 项目容器化

## 学习目标
掌握 Docker 核心概念，能将 Week 2 的全部服务容器化。

## 上午：理论学习（3.5h）

### 1. Docker 核心概念
- **镜像（Image）**：只读模板，分层存储（UnionFS）
- **容器（Container）**：镜像的运行实例，可写层
- **Dockerfile**：构建镜像的指令集
- **Registry**：镜像仓库（Docker Hub、Harbor）

### 2. Dockerfile 最佳实践
- **多阶段构建**：编译阶段用大镜像，运行阶段用小镜像
  ```dockerfile
  # Build stage
  FROM golang:1.22-alpine AS builder
  WORKDIR /app
  COPY go.mod go.sum ./
  RUN go mod download
  COPY . .
  RUN CGO_ENABLED=0 go build -o server ./cmd/server

  # Run stage
  FROM alpine:3.19
  COPY --from=builder /app/server /server
  ENTRYPOINT ["/server"]
  ```
- 镜像大小优化：alpine 基础镜像、`.dockerignore`、合并 RUN 层
- 缓存利用：先 COPY go.mod → go mod download → 再 COPY 源码
- 非 root 用户运行：安全最佳实践

### 3. Docker 网络
- **bridge**：默认网络，容器间通过 IP 通信
- **host**：共享宿主机网络（性能最好，macOS 不支持）
- **自定义网络**：容器可通过服务名互访（推荐）

### 4. Docker Compose
- 多容器编排：一个 YAML 定义所有服务
- `depends_on`：启动依赖顺序（但不等待就绪）
- `healthcheck`：健康检查
- `volumes`：数据持久化
- `networks`：自定义网络

### 5. Docker 调试技巧
- `docker logs -f <container>`：查看日志
- `docker exec -it <container> sh`：进入容器
- `docker stats`：查看资源占用
- `docker system prune`：清理无用镜像/容器

## 下午：实战项目（4h）

### 项目：全栈容器化

```
为 Week 2 的迷你交易数据管道编写完整的 Docker 配置。

目录结构：
deploy/
├── docker-compose.yml          # 所有服务编排
├── docker-compose.infra.yml    # 仅基础设施
├── Dockerfile.api-server       # API 服务
├── Dockerfile.grpc-server      # gRPC 服务
├── Dockerfile.market-simulator # 行情模拟器
├── Dockerfile.processor        # 行情处理器
└── init/
    ├── postgres-init.sql       # PostgreSQL 建表
    └── clickhouse-init.sql     # ClickHouse 建表

docker-compose.yml 包含：
services:
  # 基础设施
  kafka, zookeeper, redis, postgres, clickhouse, etcd

  # 业务服务
  api-server:
    build: { context: .., dockerfile: deploy/Dockerfile.api-server }
    depends_on:
      postgres: { condition: service_healthy }
      redis: { condition: service_healthy }
    environment:
      - DB_HOST=postgres
      - REDIS_ADDR=redis:6379
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/health"]
      interval: 5s

  market-simulator:
    depends_on:
      kafka: { condition: service_healthy }

  processor:
    depends_on: [kafka, redis, postgres, clickhouse]

要求：
1. 所有 Go 服务用多阶段构建，最终镜像 < 30MB
2. 基础设施服务配置 healthcheck
3. 业务服务用 depends_on + condition 保证启动顺序
4. PostgreSQL 和 ClickHouse 用 init SQL 自动建表
5. 用 volumes 持久化数据库数据
6. 测试：docker-compose up -d 一键启动全部服务
```

### 验证步骤
```bash
# 构建并启动
docker-compose up -d --build

# 检查所有服务状态
docker-compose ps

# 查看日志
docker-compose logs -f api-server

# 测试 API
curl http://localhost:8080/api/v1/market/price/BTC-USD
curl http://localhost:8080/health

# 清理
docker-compose down -v
```

## 学习资源
- https://docs.docker.com/build/building/multi-stage/
- https://docs.docker.com/compose/
- https://docs.docker.com/develop/develop-images/dockerfile_best-practices/

## 晚间 LeetCode（Go 实现）
- [200. Number of Islands](https://leetcode.com/problems/number-of-islands/) — 图遍历（类比容器网络拓扑）
- [207. Course Schedule](https://leetcode.com/problems/course-schedule/) — 拓扑排序（类比服务依赖）
