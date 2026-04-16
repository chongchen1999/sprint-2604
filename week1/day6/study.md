# Week 1 · Day 6：Go 性能分析与优化

## 学习目标
掌握 Go 性能分析工具链，能定位和优化性能瓶颈。

## 上午：理论学习（3.5h）

### 1. Go 内存模型
- 堆 vs 栈：逃逸分析决定变量分配位置
- `go build -gcflags="-m"` 查看逃逸分析结果
- 减少逃逸的技巧：返回值 vs 返回指针、预分配 slice

### 2. GC（垃圾回收）
- 三色标记法：白、灰、黑
- 写屏障（Write Barrier）
- GC 触发条件：GOGC 环境变量（默认 100，即堆增长 100% 触发）
- `GODEBUG=gctrace=1` 查看 GC 日志
- 减少 GC 压力：对象复用（sync.Pool）、减少小对象分配

### 3. pprof
- CPU profiling：`runtime/pprof` 或 `net/http/pprof`
- Memory profiling：`-memprofile`
- Goroutine profiling：查看 goroutine 数量和堆栈
- Block profiling：查看阻塞在哪
- `go tool pprof` 命令行交互：top、list、web
- 火焰图（Flame Graph）可视化

### 4. Race Detector
- `go run -race` / `go test -race`
- 原理：记录每次内存访问的 goroutine 和时间戳
- 性能开销：2-10x 减速，仅用于测试

### 5. Benchmark
- `func BenchmarkXxx(b *testing.B)` 编写基准测试
- `b.ResetTimer()`、`b.ReportAllocs()`
- `go test -bench=. -benchmem`
- `benchstat` 对比两次基准结果

## 下午：实战练习（4h）

### 练习 1：分析爬虫性能
```
为 Day 2 的并发爬虫添加 pprof 支持：
1. 启动 pprof HTTP server（:6060）
2. 运行爬虫，用 go tool pprof 抓取 30 秒 CPU profile
3. 生成火焰图，找出 CPU 热点
4. 查看 heap profile，找出内存分配热点
5. 记录优化前后的 benchmark 对比
```

### 练习 2：优化 API Server
```
为 Day 3 的 Gin API 做性能优化：
1. 编写 Benchmark 测试 CreateOrder API 的吞吐量
2. 用 pprof 找出瓶颈（JSON 序列化？锁竞争？内存分配？）
3. 优化方案：
   - 用 sync.Pool 复用 JSON encoder
   - 用 RWMutex 替代 Mutex（读多写少场景）
   - 预分配 slice 容量
4. 用 benchstat 对比优化前后：
   - QPS 提升多少？
   - 每次操作分配减少多少？
```

### 练习 3：逃逸分析练习
```
编写以下 3 组函数对比，用 -gcflags="-m" 分析逃逸：
1. 返回值 vs 返回指针
   func newOrderValue() Order { ... }
   func newOrderPointer() *Order { ... }
2. 小 slice vs 大 slice
   func smallSlice() [10]int { ... }
   func bigSlice() []int { make([]int, 10000) }
3. interface 包装
   func direct(o Order) string { ... }
   func indirect(o interface{}) string { ... }
为每组编写 Benchmark，对比性能差异。
```

### 练习 4：sync.Pool 实战
```
实现一个对象池化的 JSON 响应 Writer：
- 不用 Pool：每次 json.Marshal 分配新 []byte
- 用 Pool：复用 bytes.Buffer
Benchmark 对比：10000 次序列化的耗时和内存分配次数。
```

## 学习资源
- https://go.dev/blog/pprof
- https://pkg.go.dev/runtime/pprof
- https://go.dev/doc/diagnostics

## 晚间 LeetCode（Go 实现）
- [295. Find Median from Data Stream](https://leetcode.com/problems/find-median-from-data-stream/) — 堆优化
- [460. LFU Cache](https://leetcode.com/problems/lfu-cache/) — 复杂数据结构性能优化
