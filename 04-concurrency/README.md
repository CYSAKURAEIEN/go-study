# Module 4: Concurrency - Go's Superpower

Learn goroutines and channels - Go's approach to concurrent programming!

## Why Concurrency Matters

Go's concurrency model is one of its best features. It's simpler and more powerful than Java's threads.

| Java | Go |
|------|-----|
| Threads (heavy) | Goroutines (lightweight) |
| synchronized, locks | Channels (message passing) |
| Thread pools | Go runtime manages goroutines |
| Executor framework | Simple `go` keyword |

## Topics Covered

1. Goroutines (vs Java Threads)
2. Channels (communication between goroutines)
3. Channel Directions
4. Select Statement
5. Sync Package (Mutex, WaitGroup)
6. Common Patterns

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

Channels are Go's way of communicating between goroutines.

**Philosophy:** "Don't communicate by sharing memory; share memory by communicating"

### Basic Channel Operations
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

### Example: Worker Pattern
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

## 3. Channel Directions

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

## 4. Select Statement

Like switch for channels (similar to Java's Selector for NIO).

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

## 5. Sync Package

### WaitGroup (like CountDownLatch in Java)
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

### Mutex (like synchronized in Java)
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

### RWMutex (Read-Write Lock)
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

## 6. Common Patterns

### Pipeline Pattern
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

### Fan-Out, Fan-In Pattern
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

## Best Practices

1. **Always handle goroutine termination** - use channels or context
2. **Close channels from sender** - never from receiver
3. **Use select with timeout** - avoid blocking forever
4. **Prefer channels over mutexes** - for communication
5. **Use mutexes for state** - for protecting shared state
6. **WaitGroup for coordination** - waiting for multiple goroutines

## Common Pitfalls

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

## Key Takeaways

1. **Goroutines are cheap** - create as many as needed
2. **Channels for communication** - not shared memory
3. **Select for multiplexing** - handle multiple channels
4. **WaitGroup for synchronization** - wait for completion
5. **Context for cancellation** - (covered in advanced topics)
6. **Race detector** - `go run -race` catches race conditions

This is Go's secret weapon. Master it!
