# Week 3 · Day 2：Kubernetes 核心 + 服务部署

## 学习目标
掌握 K8s 核心资源对象，能将服务部署到 K8s 集群。

## 上午：理论学习（3.5h）

### 1. K8s 架构
- **Control Plane**：kube-apiserver、etcd、kube-scheduler、controller-manager
- **Worker Node**：kubelet、kube-proxy、container runtime
- 声明式 API：描述期望状态，K8s 自动达到

### 2. 核心资源对象
- **Pod**：最小调度单元，一个或多个容器
- **Deployment**：管理 Pod 副本数，支持滚动更新和回滚
- **Service**：服务发现和负载均衡
  - ClusterIP：集群内部访问
  - NodePort：外部通过节点端口访问
  - LoadBalancer：云平台负载均衡
- **ConfigMap / Secret**：配置和敏感信息管理
- **Namespace**：资源隔离

### 3. 部署策略
- **Rolling Update**：逐步替换旧 Pod，`maxSurge` + `maxUnavailable`
- **Recreate**：停掉所有旧 Pod，再启动新 Pod
- **Canary**：部署少量新版本，观察指标后全量发布
- **Blue-Green**：两套环境切换

### 4. 健康检查
- **livenessProbe**：存活检查，失败则重启容器
- **readinessProbe**：就绪检查，失败则从 Service 摘除流量
- **startupProbe**：启动检查，启动慢的应用使用
- 检查方式：HTTP GET、TCP Socket、Exec Command

### 5. HPA（Horizontal Pod Autoscaler）
- 根据 CPU/内存/自定义指标自动扩缩容
- `minReplicas` / `maxReplicas` / `targetCPUUtilizationPercentage`

## 下午：实战项目（4h）

### 项目：K8s 部署交易系统

```
用 Minikube 搭建本地 K8s 集群，部署 Week 2 的服务。

Step 1：安装 Minikube
minikube start --cpus=4 --memory=8192

Step 2：编写 K8s 资源文件
k8s/
├── namespace.yaml
├── configmap.yaml
├── secret.yaml
├── redis/
│   ├── deployment.yaml
│   └── service.yaml
├── postgres/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── pvc.yaml           # 持久化卷
├── api-server/
│   ├── deployment.yaml
│   ├── service.yaml
│   └── hpa.yaml
└── grpc-server/
    ├── deployment.yaml
    └── service.yaml

api-server Deployment 示例：

apiVersion: apps/v1
kind: Deployment
metadata:
  name: api-server
  namespace: trading
spec:
  replicas: 2
  selector:
    matchLabels: { app: api-server }
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  template:
    spec:
      containers:
      - name: api-server
        image: trading/api-server:latest
        ports: [{ containerPort: 8080 }]
        envFrom:
        - configMapRef: { name: trading-config }
        - secretRef: { name: trading-secrets }
        livenessProbe:
          httpGet: { path: /health, port: 8080 }
          initialDelaySeconds: 5
          periodSeconds: 10
        readinessProbe:
          httpGet: { path: /ready, port: 8080 }
          initialDelaySeconds: 3
          periodSeconds: 5
        resources:
          requests: { cpu: 100m, memory: 128Mi }
          limits: { cpu: 500m, memory: 256Mi }

要求：
1. 所有服务部署到 trading namespace
2. 数据库配置通过 ConfigMap 传入
3. 密码通过 Secret 传入
4. PostgreSQL 用 PVC 持久化数据
5. API Server 配置 HPA（CPU > 70% 扩容，2-5 副本）
6. 配置 liveness 和 readiness probe
7. 实现滚动更新：修改代码后 apply 新版本
```

### 验证步骤
```bash
kubectl apply -f k8s/ -R
kubectl get pods -n trading -w
kubectl describe pod <pod-name> -n trading
kubectl logs -f deployment/api-server -n trading
kubectl port-forward svc/api-server 8080:8080 -n trading
curl http://localhost:8080/health

# 测试滚动更新
kubectl set image deployment/api-server api-server=trading/api-server:v2 -n trading
kubectl rollout status deployment/api-server -n trading

# 测试 HPA（需要 metrics-server）
kubectl get hpa -n trading -w
```

## 学习资源
- https://kubernetes.io/docs/tutorials/kubernetes-basics/
- https://kubernetes.io/docs/concepts/workloads/controllers/deployment/
- https://minikube.sigs.k8s.io/docs/start/

## 晚间 LeetCode（Go 实现）
- [621. Task Scheduler](https://leetcode.com/problems/task-scheduler/) — 调度算法
- [1882. Process Tasks Using Servers](https://leetcode.com/problems/process-tasks-using-servers/) — 服务器任务分配
