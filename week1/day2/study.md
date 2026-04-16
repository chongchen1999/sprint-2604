# Week 1 · Day 2：Goroutine + Channel + 并发原语

## 学习目标
深入理解 Go 并发模型，能编写安全的并发程序。

## 上午：理论学习（3.5h）

### 1. Goroutine
- CSP 模型 vs 共享内存模型
- Goroutine vs OS Thread：栈空间（2KB vs 1MB）、调度方式
- GMP 模型概述：G（goroutine）、M（OS thread）、P（processor）
- Goroutine 泄漏：常见原因和检测方法

### 2. Channel
- 无缓冲 channel：同步通信，发送和接收互相阻塞
- 有缓冲 channel：异步通信，满了才阻塞
- 方向限定：`chan<-`（只写）、`<-chan`（只读）
- 关闭 channel：`close(ch)`，只有发送方关闭，range 遍历
- nil channel 的行为：永远阻塞

### 3. Select
- 多路复用：同时等待多个 channel
- default 分支：非阻塞操作
- 随机选择：多个 case 同时就绪时随机执行

### 4. Context
- `context.Background()` / `context.TODO()`
- `context.WithCancel`：手动取消
- `context.WithTimeout` / `context.WithDeadline`：超时控制
- `context.WithValue`：传递请求级数据（谨慎使用）
- Context 在 HTTP/gRPC 请求链中的传播

### 5. sync 包
- `sync.Mutex` / `sync.RWMutex`：互斥锁 / 读写锁
- `sync.WaitGroup`：等待一组 goroutine 完成
- `sync.Once`：保证只执行一次（单例模式）
- `sync.Map`：并发安全 map（适用场景：读多写少）
- `sync.Pool`：对象复用，减少 GC 压力

## 下午：实战练习（4h）

### 练习 1：Channel 基础
```
实现一个 Pipeline 模式：
- generator(nums ...int) <-chan int     // 将数字发送到 channel
- square(in <-chan int) <-chan int       // 将输入平方后输出
- printer(in <-chan int)                  // 打印结果
用 channel 将三个阶段串联，并正确处理关闭。
```

### 练习 2：Fan-out / Fan-in
```
实现一个并发 URL 检测器：
- 输入 100 个 URL
- Fan-out：启动 10 个 worker goroutine 并发检测
- Fan-in：将所有结果汇聚到一个 channel
- 用 context.WithTimeout 设置 5 秒总超时
- 返回 []Result{URL, StatusCode, Latency, Error}
```

### 练习 3：并发爬虫（核心项目）
```
实现一个并发网页爬虫（从一个种子 URL 出发）：
- 用 channel 做任务队列
- 用 sync.Map 记录已访问 URL，避免重复
- 用 semaphore（带缓冲 channel）控制最大并发数为 20
- 用 context.WithTimeout 控制总运行时间不超过 30 秒
- 爬取深度限制为 3 层
- 输出：所有抓取到的 URL 和页面标题
```

### 练习 4：生产者-消费者
```
模拟一个交易订单处理系统：
- 3 个 producer goroutine 生成随机订单（Order{ID, Symbol, Price, Qty}）
- 1 个 buffered channel（容量 100）作为队列
- 5 个 consumer goroutine 处理订单（模拟 50ms 延迟）
- 用 WaitGroup 等待所有订单处理完成
- 统计：总订单数、处理速率、平均延迟
```

### 练习 5：Race Condition 调试
```
以下代码有竞态问题，找出并修复：
var counter int
for i := 0; i < 1000; i++ {
    go func() { counter++ }()
}
time.Sleep(time.Second)
fmt.Println(counter)

三种修复方式各写一版：Mutex、atomic、channel。
用 go run -race 验证修复结果。
```

## 学习资源
- 《The Go Programming Language》第 8-9 章
- https://gobyexample.com/goroutines
- https://go.dev/blog/pipelines
- https://go.dev/blog/context

## 晚间 LeetCode（Go 实现）
- [1115. Print FooBar Alternately](https://leetcode.com/problems/print-foobar-alternately/) — channel 同步
- [1116. Print Zero Even Odd](https://leetcode.com/problems/print-zero-even-odd/) — 多 goroutine 协调
