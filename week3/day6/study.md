# Week 3 · Day 6：CI/CD（GitHub Actions + ArgoCD）

## 学习目标
掌握 CI/CD 流水线搭建，实现代码提交到自动部署的全流程。

## 上午：理论学习（3.5h）

### 1. CI/CD 概念
- **CI（Continuous Integration）**：每次提交自动构建 + 测试
- **CD（Continuous Delivery）**：自动部署到预发环境，手动发布生产
- **CD（Continuous Deployment）**：完全自动化部署到生产
- 核心价值：快速反馈、减少人工失误、加速迭代

### 2. GitHub Actions
- **Workflow**：`.github/workflows/xxx.yml`，一个 CI/CD 流程
- **Trigger**：push、pull_request、schedule、manual
- **Job**：一组 Step，可并行执行
- **Step**：单个操作，使用 Action 或 run shell
- **Artifact**：Job 间传递文件
- **Secret**：存储敏感信息（密码、token）

### 3. Docker 镜像构建与推送
- 构建镜像：`docker/build-push-action`
- 推送到 Registry：Docker Hub / GitHub Container Registry（ghcr.io）
- 镜像 Tag 策略：`latest`、`git-sha`、`semver`

### 4. ArgoCD（GitOps）
- GitOps 理念：Git 仓库是唯一真实来源
- 工作流程：代码变更 → CI 构建镜像 → 更新 K8s YAML → ArgoCD 自动同步
- 核心功能：自动同步、手动同步、回滚、健康检查
- Application CRD：定义源仓库和目标集群

### 5. 完整 CI/CD 流程
```
Push Code → GitHub Actions:
  1. Lint（golangci-lint）
  2. Test（go test -race）
  3. Build Docker Image
  4. Push to Registry
  5. Update K8s manifest（image tag）
→ ArgoCD 检测变更 → 自动部署到 K8s
```

## 下午：实战项目（4h）

### 项目：完整 CI/CD 流水线

```
Part 1：GitHub Actions Workflow

.github/workflows/ci.yml:

name: CI/CD Pipeline
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - uses: golangci/golangci-lint-action@v4
        with: { version: latest }

  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:16
        env: { POSTGRES_PASSWORD: test }
        ports: ['5432:5432']
      redis:
        image: redis:7
        ports: ['6379:6379']
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - run: go test -race -coverprofile=coverage.out ./...
      - uses: codecov/codecov-action@v4

  build:
    needs: [lint, test]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: docker/setup-buildx-action@v3
      - uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}
      - uses: docker/build-push-action@v5
        with:
          push: true
          tags: ghcr.io/${{ github.repository }}/api-server:${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

Part 2：本地 ArgoCD 安装（Minikube）

kubectl create namespace argocd
kubectl apply -n argocd -f https://raw.githubusercontent.com/argoproj/argo-cd/stable/manifests/install.yaml
kubectl port-forward svc/argocd-server -n argocd 8443:443

创建 Application：
apiVersion: argoproj.io/v1alpha1
kind: Application
metadata:
  name: trading-system
  namespace: argocd
spec:
  project: default
  source:
    repoURL: https://github.com/<your-repo>
    path: k8s
    targetRevision: main
  destination:
    server: https://kubernetes.default.svc
    namespace: trading
  syncPolicy:
    automated:
      prune: true
      selfHeal: true

Part 3：Makefile 整合

Makefile:
.PHONY: lint test build docker-build deploy

lint:
	golangci-lint run ./...

test:
	go test -race -cover ./...

build:
	CGO_ENABLED=0 go build -o bin/api-server ./cmd/api-server

docker-build:
	docker build -t trading/api-server:$(shell git rev-parse --short HEAD) -f deploy/Dockerfile.api-server .

deploy:
	kubectl apply -f k8s/ -R

要求：
1. PR 触发 lint + test，main 分支触发 build + deploy
2. 测试需要 PostgreSQL 和 Redis 服务（GitHub Actions services）
3. 构建 Docker 镜像推送到 ghcr.io
4. ArgoCD 自动同步 K8s 部署
5. Makefile 支持本地开发全流程
```

## 学习资源
- https://docs.github.com/en/actions
- https://argo-cd.readthedocs.io/en/stable/
- https://docs.docker.com/build/ci/github-actions/

## 晚间 LeetCode（Go 实现）
- [210. Course Schedule II](https://leetcode.com/problems/course-schedule-ii/) — 拓扑排序（CI 流水线依赖）
- [1136. Parallel Courses](https://leetcode.com/problems/parallel-courses/) — 并行任务调度
