# 模块 4：并发 - Go 的超能力

学习 goroutines 和 channels - Go 的并发编程方法！

## 为什么并发很重要

Go 的并发模型是其最佳特性之一。它比 Java 的线程更简单、更强大。

| Java | Go |
|------|-----|
| Threads（重量级） | Goroutines（轻量级） |
| synchronized、locks | Channels（消息传递） |
| Thread pools | Go 运行时管理 goroutines |
| Executor framework | 简单的 `go` 关键字 |

## 涵盖的主题

1. Goroutines（vs Java Threads）
2. Channels（goroutines 之间的通信）
3. Channel 方向
4. Select 语句
5. Sync 包（Mutex、WaitGroup）
6. 常见模式

## 1. Goroutines

### Java
```java
new Thread(() -> {
    System.out.println("Running in thread");
}).start();

// Or with ExecutorService
ExecutorService executor = Executors.newFixedThreadPool(10);
executor.submit(() -> doWork());
```

### Go
```go
// Just add 'go' before function call!
go func() {
    fmt.Println("Running in goroutine")
}()

go doWork()  // Run any function concurrently

// Goroutines are:
// - Lightweight (2KB stack vs 1MB for thread)
// - Managed by Go runtime
// - Very cheap - can have millions
```

## 2. Channels

Channels 是 Go 在 goroutines 之间通信的方式。

**哲学：** "不要通过共享内存来通信；通过通信来共享内存"

### 基本 Channel 操作
```go
// Create channel
ch := make(chan int)

// Send to channel (blocks until received)
ch <- 42

// Receive from channel (blocks until sent)
value := <-ch

// Buffered channel (doesn't block until full)
ch := make(chan int, 100)
```

### 示例：Worker 模式
```go
func worker(jobs <-chan int, results chan<- int) {
    for job := range jobs {
        results <- job * 2  // Process job
    }
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)

    // Start 3 workers
    for w := 1; w <= 3; w++ {
        go worker(jobs, results)
    }

    // Send jobs
    for j := 1; j <= 9; j++ {
        jobs <- j
    }
    close(jobs)

    // Collect results
    for a := 1; a <= 9; a++ {
        <-results
    }
}
```

## 3. Channel 方向

```go
// Send-only channel
func sendData(ch chan<- int) {
    ch <- 42
}

// Receive-only channel
func receiveData(ch <-chan int) {
    value := <-ch
}

// Bidirectional
func bothWays(ch chan int) {
    ch <- 42
    value := <-ch
}
```

## 4. Select 语句

类似 channels 的 switch（类似 Java 的 NIO Selector）。

```go
select {
case msg1 := <-ch1:
    fmt.Println("Received from ch1:", msg1)
case msg2 := <-ch2:
    fmt.Println("Received from ch2:", msg2)
case ch3 <- 42:
    fmt.Println("Sent to ch3")
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
default:
    fmt.Println("No communication ready")
}
```

## 5. Sync 包

### WaitGroup（类似 Java 中的 CountDownLatch）
```go
var wg sync.WaitGroup

for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println("Worker", id)
    }(i)
}

wg.Wait()  // Wait for all goroutines
```

### Mutex（类似 Java 中的 synchronized）
```go
var mu sync.Mutex
var counter int

mu.Lock()
counter++
mu.Unlock()

// Or with defer
mu.Lock()
defer mu.Unlock()
counter++
```

### RWMutex（读写锁）
```go
var rwmu sync.RWMutex

// Multiple readers
rwmu.RLock()
value := data
rwmu.RUnlock()

// Single writer
rwmu.Lock()
data = newValue
rwmu.Unlock()
```

## 6. 常见模式

### Pipeline 模式
```go
func generator(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

// Usage: generator -> square
for n := range square(generator(1, 2, 3, 4)) {
    fmt.Println(n)  // 1, 4, 9, 16
}
```

### Fan-Out、Fan-In 模式
```go
// Multiple workers (fan-out)
// Combine results (fan-in)
func fanIn(channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for n := range c {
                out <- n
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}
```

### Worker Pool
```go
func workerPool(jobs <-chan Job, workers int) <-chan Result {
    results := make(chan Result)

    var wg sync.WaitGroup
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }

    go func() {
        wg.Wait()
        close(results)
    }()

    return results
}
```

## 最佳实践

1. **始终处理 goroutine 终止** - 使用 channels 或 context
2. **从发送方关闭 channel** - 永远不要从接收方关闭
3. **使用带超时的 select** - 避免永久阻塞
4. **优先使用 channels 而非 mutexes** - 用于通信
5. **使用 mutexes 保护状态** - 用于保护共享状态
6. **使用 WaitGroup 进行协调** - 等待多个 goroutines

## 常见陷阱

```go
// BAD: Goroutine leak
go func() {
    <-ch  // If nothing sent, goroutine stuck forever
}()

// GOOD: Use select with timeout
go func() {
    select {
    case <-ch:
    case <-time.After(5 * time.Second):
        return
    }
}()

// BAD: Race condition
counter++  // Multiple goroutines

// GOOD: Use mutex or channel
mu.Lock()
counter++
mu.Unlock()

// BAD: Closing received channel
close(ch)  // Don't close if you're receiving

// GOOD: Close from sender
for i := range someData {
    ch <- i
}
close(ch)
```

## 关键要点

1. **Goroutines 很便宜** - 按需创建
2. **Channels 用于通信** - 而非共享内存
3. **Select 用于多路复用** - 处理多个 channels
4. **WaitGroup 用于同步** - 等待完成
5. **Context 用于取消** -（在高级主题中介绍）
6. **竞态检测器** - `go run -race` 捕获竞态条件

这是 Go 的秘密武器。掌握它！
