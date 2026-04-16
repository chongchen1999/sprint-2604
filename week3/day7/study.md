# Week 3 · Day 7：复盘 + 全栈可观测性整合

## 学习目标
确保 Week 2 的项目完整具备：容器化 + K8s 部署 + 监控 + 追踪 + 日志 + CI/CD。

## 上午：知识复盘（3h）

### 自测题（闭卷）

**Docker：**
1. 多阶段构建的意义？如何利用缓存减少构建时间？
2. Docker 网络中，bridge 和 host 模式的区别？
3. docker-compose 中 depends_on 能保证服务就绪吗？如何解决？

**Kubernetes：**
4. Deployment 和 Pod 的关系？为什么不直接创建 Pod？
5. livenessProbe 和 readinessProbe 的区别？配错了会怎样？
6. HPA 的扩容和缩容策略？如何避免频繁扩缩？
7. 滚动更新中 maxSurge 和 maxUnavailable 的含义？

**Prometheus + Grafana：**
8. Counter、Gauge、Histogram 的区别？各举一个适用场景。
9. 写出计算 P99 延迟的 PromQL。
10. SRE 四大黄金信号是什么？

**OpenTelemetry：**
11. Trace、Span、SpanContext 的关系？
12. Context 在 HTTP → gRPC → DB 调用链中如何传播？
13. 采样策略 AlwaysSample vs ParentBased 的区别？

**日志：**
14. 结构化日志 vs 非结构化日志的优势？
15. Loki 为什么不索引日志内容？这带来什么限制？

**CI/CD：**
16. GitHub Actions 中 Job 和 Step 的区别？
17. GitOps 的核心理念？ArgoCD 如何实现自动部署？

## 下午：整合验证（5h）

### 全链路验证检查清单

```
Step 1：一键启动
docker-compose up -d --build
kubectl apply -f k8s/ -R
验证所有 Pod 都 Running。

Step 2：功能验证
curl http://localhost:8080/api/v1/market/price/BTC-USD     ✓
curl http://localhost:8080/api/v1/orders                    ✓
curl http://localhost:8080/api/v1/leaderboard/top/10        ✓
curl http://localhost:8080/health                           ✓
curl http://localhost:8080/metrics                          ✓

Step 3：监控验证（Prometheus + Grafana）
- 打开 Grafana（localhost:3000）
- Trading Dashboard 有数据展示
- QPS、延迟、错误率面板正常
- Goroutine 数量和 GC 指标正常
截图保存。

Step 4：链路追踪验证（Jaeger）
- 打开 Jaeger UI（localhost:16686）
- 选择 api-server 服务
- 查看一个 Trace，验证 Span 树完整：
  HTTP → gRPC → DB + Redis + Kafka
截图保存。

Step 5：日志验证（Loki + Grafana）
- Grafana → Explore → Loki
- 查询：{app="api-server"} |= "order"
- 验证 trace_id 关联：点击 trace_id 跳转到 Jaeger
截图保存。

Step 6：告警验证
- 模拟高错误率（连续调用不存在的接口）
- 验证 Prometheus AlertManager 触发告警
- 验证 Loki 日志告警触发

Step 7：CI 验证
- 提交代码到 GitHub
- 验证 GitHub Actions 流水线自动运行
- lint → test → build 全部绿灯
截图保存。
```

### 项目最终交付物清单
- [ ] docker-compose.yml 一键启动全部基础设施 + 服务
- [ ] K8s 资源文件完整
- [ ] Grafana Dashboard JSON 导出
- [ ] docs/ 目录包含：架构图、监控截图、Trace 截图、日志截图
- [ ] .github/workflows/ci.yml CI 流水线
- [ ] README 更新：新增可观测性章节
- [ ] 代码 push 到 GitHub

## 晚间：Week 3 总结
```
写一页纸总结：
- 可观测性三大支柱的关系和配合方式
- K8s 部署的核心最佳实践
- CI/CD 流水线的设计原则
- 本周最大的收获和最耗时的坑
```
