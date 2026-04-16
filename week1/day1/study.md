# Week 1 · Day 1：Go 语法速通

## 学习目标
掌握 Go 语言核心语法，能独立编写基础程序。

## 上午：理论学习（3.5h）

### 1. 基本类型与变量声明
- 值类型：int、float64、bool、string、array、struct
- 引用类型：slice、map、channel、pointer
- 声明方式：`var`、`:=`、`const`、`iota`
- 零值机制：每种类型的零值是什么，为什么 Go 要设计零值

### 2. 复合类型
- **Slice**：底层数组 + len + cap，append 扩容策略（<1024 翻倍，之后 1.25x）
- **Map**：哈希表实现，无序遍历，并发不安全
- **Struct**：值语义 vs 指针语义，嵌入（embedding）实现"继承"

### 3. Interface
- 隐式实现（duck typing），空接口 `interface{}`/`any`
- 接口组合：`io.ReadWriter = io.Reader + io.Writer`
- 类型断言 `v, ok := x.(Type)` 和 type switch
- 接口值的内部结构：(type, value) 二元组

### 4. Error Handling
- `error` 接口：`Error() string`
- 自定义错误类型，`errors.New`，`fmt.Errorf` + `%w`
- `errors.Is` / `errors.As` 错误链判断
- panic / recover 使用场景（仅用于不可恢复错误）

### 5. 函数与方法
- 多返回值，命名返回值
- 值接收者 vs 指针接收者
- 闭包与匿名函数
- defer 执行顺序（LIFO）

## 下午：实战练习（4h）

### 练习 1：类型系统热身
```
实现一个通用的 Stack[T any] 泛型栈，支持 Push/Pop/Peek/Size。
要求用 slice 作为底层存储，Pop 空栈时返回 error。
```

### 练习 2：Interface 实战
```
设计一个 Shape 接口（Area() float64, Perimeter() float64），
实现 Circle、Rectangle、Triangle 三个类型。
编写函数 PrintShapeInfo(s Shape) 打印所有信息。
用 type switch 实现 Describe(s Shape) string 返回形状描述。
```

### 练习 3：Error Handling
```
实现一个简易的配置文件解析器：
- 读取 key=value 格式的文件
- 自定义 ParseError{Line int, Message string}
- 支持 errors.Is 判断 ErrKeyNotFound
- 支持 errors.As 提取 ParseError 的行号信息
```

### 练习 4：Slice 深度理解
```
实现以下函数（不使用标准库）：
- Filter[T any](slice []T, fn func(T) bool) []T
- Map[T, U any](slice []T, fn func(T) U) []U
- Reduce[T, U any](slice []T, init U, fn func(U, T) U) U
为每个函数编写 3 个测试用例。
```

### 练习 5：Struct + 嵌入
```
设计一个简单的银行账户系统：
- BaseAccount{ID, Name, Balance}
- SavingsAccount 嵌入 BaseAccount，额外有 InterestRate
- 实现 Deposit/Withdraw/Transfer 方法
- Withdraw 余额不足时返回自定义 InsufficientFundsError
```

## 学习资源
- 《The Go Programming Language》第 1-4 章
- https://go.dev/tour（完成 Basics 部分）
- https://gobyexample.com（对照每个知识点看示例）

## 晚间 LeetCode（Go 实现）
- [1. Two Sum](https://leetcode.com/problems/two-sum/) — 熟悉 map 用法
- [20. Valid Parentheses](https://leetcode.com/problems/valid-parentheses/) — 熟悉 slice 当栈用
