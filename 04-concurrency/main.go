package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	fmt.Println("=== Go Concurrency for Java Developers ===\n")

	demonstrateGoroutines()
	demonstrateChannels()
	demonstrateBufferedChannels()
	demonstrateSelect()
	demonstrateWaitGroup()
	demonstrateMutex()
	demonstrateWorkerPool()
	demonstratePipeline()

	fmt.Println("\n=== All examples completed! ===")
}

// 1. Goroutines Basics
func demonstrateGoroutines() {
	fmt.Println("--- 1. Goroutines ---")

	// Sequential execution
	fmt.Println("Sequential:")
	say("Hello", 2)
	say("World", 2)

	// Concurrent execution with goroutines
	fmt.Println("\nConcurrent (with goroutines):")
	go say("Hello", 3)
	go say("World", 3)

	// Need to wait, or program exits before goroutines finish
	time.Sleep(time.Second * 2)

	// Anonymous goroutine
	go func() {
		fmt.Println("Anonymous goroutine!")
	}()

	time.Sleep(time.Millisecond * 100)
	fmt.Println()
}

func say(text string, times int) {
	for i := 0; i < times; i++ {
		fmt.Printf("%s ", text)
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Println()
}

// 2. Channels - Communication between goroutines
func demonstrateChannels() {
	fmt.Println("--- 2. Channels ---")

	// Create unbuffered channel
	messages := make(chan string)

	// Send in goroutine (must be concurrent, or it blocks)
	go func() {
		messages <- "ping"  // Send
	}()

	// Receive
	msg := <-messages  // Receive (blocks until value available)
	fmt.Println("Received:", msg)

	// Bidirectional communication
	responses := make(chan string)
	go processRequest(responses)
	fmt.Println(<-responses)

	// Channel with multiple values
	jobs := make(chan int)
	done := make(chan bool)

	go func() {
		for {
			j, more := <-jobs
			if more {
				fmt.Printf("Received job %d\n", j)
			} else {
				fmt.Println("Received all jobs")
				done <- true
				return
			}
		}
	}()

	for j := 1; j <= 3; j++ {
		jobs <- j
	}
	close(jobs)  // Close channel when done sending
	<-done

	fmt.Println()
}

func processRequest(ch chan string) {
	time.Sleep(100 * time.Millisecond)
	ch <- "Request processed!"
}

// 3. Buffered Channels
func demonstrateBufferedChannels() {
	fmt.Println("--- 3. Buffered Channels ---")

	// Buffered channel (capacity 2)
	ch := make(chan string, 2)

	// Can send without receiver (up to capacity)
	ch <- "first"
	ch <- "second"
	// ch <- "third"  // Would block - buffer full!

	fmt.Println(<-ch)
	fmt.Println(<-ch)

	// Use case: limiting concurrency
	maxConcurrent := 3
	sem := make(chan bool, maxConcurrent)

	for i := 1; i <= 10; i++ {
		sem <- true  // Acquire
		go func(id int) {
			defer func() { <-sem }()  // Release
			fmt.Printf("Worker %d working...\n", id)
			time.Sleep(100 * time.Millisecond)
		}(i)
	}

	// Wait for all to complete
	for i := 0; i < cap(sem); i++ {
		sem <- true
	}

	fmt.Println()
}

// 4. Select Statement - Multiplexing channels
func demonstrateSelect() {
	fmt.Println("--- 4. Select Statement ---")

	c1 := make(chan string)
	c2 := make(chan string)

	go func() {
		time.Sleep(100 * time.Millisecond)
		c1 <- "one"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		c2 <- "two"
	}()

	// Receive from whichever is ready first
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-c1:
			fmt.Println("Received from c1:", msg1)
		case msg2 := <-c2:
			fmt.Println("Received from c2:", msg2)
		}
	}

	// Select with timeout
	ch := make(chan string)
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	select {
	case res := <-ch:
		fmt.Println(res)
	case <-time.After(500 * time.Millisecond):
		fmt.Println("Timeout! Operation took too long")
	}

	// Non-blocking select with default
	messages := make(chan string)
	signals := make(chan bool)

	select {
	case msg := <-messages:
		fmt.Println("Received message:", msg)
	default:
		fmt.Println("No message received (non-blocking)")
	}

	select {
	case messages <- "hi":
		fmt.Println("Sent message")
	default:
		fmt.Println("No one to receive (non-blocking)")
	}

	select {
	case <-signals:
		fmt.Println("Signal received")
	default:
		fmt.Println("No signal (non-blocking)")
	}

	fmt.Println()
}

// 5. WaitGroup - Wait for multiple goroutines
func demonstrateWaitGroup() {
	fmt.Println("--- 5. WaitGroup ---")

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1)  // Increment counter

		go func(id int) {
			defer wg.Done()  // Decrement counter when done
			fmt.Printf("Worker %d starting\n", id)
			time.Sleep(time.Millisecond * time.Duration(100*id))
			fmt.Printf("Worker %d done\n", id)
		}(i)
	}

	wg.Wait()  // Block until counter is zero
	fmt.Println("All workers completed!")

	fmt.Println()
}

// 6. Mutex - Protecting shared state
func demonstrateMutex() {
	fmt.Println("--- 6. Mutex ---")

	// Counter without protection (race condition!)
	unsafeCounter := 0
	var wg1 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg1.Add(1)
		go func() {
			defer wg1.Done()
			unsafeCounter++  // RACE CONDITION!
		}()
	}
	wg1.Wait()
	fmt.Printf("Unsafe counter: %d (expected 1000, but races!)\n", unsafeCounter)

	// Counter with mutex protection
	safeCounter := 0
	var mu sync.Mutex
	var wg2 sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			mu.Lock()
			safeCounter++
			mu.Unlock()
		}()
	}
	wg2.Wait()
	fmt.Printf("Safe counter: %d (correct!)\n", safeCounter)

	// Read-Write Mutex
	data := make(map[string]int)
	var rwMu sync.RWMutex

	// Multiple readers can run concurrently
	for i := 0; i < 3; i++ {
		go func(id int) {
			rwMu.RLock()
			defer rwMu.RUnlock()
			fmt.Printf("Reader %d: %v\n", id, data)
			time.Sleep(100 * time.Millisecond)
		}(i)
	}

	time.Sleep(50 * time.Millisecond)

	// Writer gets exclusive access
	rwMu.Lock()
	data["key"] = 42
	fmt.Println("Writer: updated data")
	rwMu.Unlock()

	time.Sleep(200 * time.Millisecond)
	fmt.Println()
}

// 7. Worker Pool Pattern
func demonstrateWorkerPool() {
	fmt.Println("--- 7. Worker Pool Pattern ---")

	const numJobs = 10
	const numWorkers = 3

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// Start workers
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// Send jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// Collect results
	for a := 1; a <= numJobs; a++ {
		result := <-results
		fmt.Printf("Result: %d\n", result)
	}

	fmt.Println()
}

func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs {
		fmt.Printf("Worker %d processing job %d\n", id, j)
		time.Sleep(100 * time.Millisecond)
		results <- j * 2
	}
}

// 8. Pipeline Pattern
func demonstratePipeline() {
	fmt.Println("--- 8. Pipeline Pattern ---")

	// Stage 1: Generate numbers
	nums := generator(2, 3, 4, 5)

	// Stage 2: Square them
	squares := square(nums)

	// Stage 3: Sum them
	sum := sum(squares)

	fmt.Printf("Sum of squares: %d\n", sum)

	// Another example: processing pipeline
	fmt.Println("\nData processing pipeline:")
	data := []int{1, 2, 3, 4, 5}

	stage1 := generate(data)
	stage2 := multiply(stage1, 2)
	stage3 := add(stage2, 10)

	for result := range stage3 {
		fmt.Printf("%d ", result)
	}
	fmt.Println()

	fmt.Println()
}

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

func sum(in <-chan int) int {
	total := 0
	for n := range in {
		total += n
	}
	return total
}

func generate(nums []int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func multiply(in <-chan int, factor int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n * factor
		}
		close(out)
	}()
	return out
}

func add(in <-chan int, addend int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- n + addend
		}
		close(out)
	}()
	return out
}

// Bonus: Fan-out/Fan-in pattern
func fanOutFanIn() {
	// Fan-out: distribute work to multiple workers
	// Fan-in: combine results from multiple workers
	fmt.Println("--- Bonus: Fan-Out/Fan-In ---")

	in := generator(1, 2, 3, 4, 5, 6, 7, 8)

	// Fan-out to multiple workers
	c1 := square(in)
	c2 := square(in)

	// Fan-in results
	for n := range merge(c1, c2) {
		fmt.Println(n)
	}
}

func merge(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup

	wg.Add(len(channels))
	for _, c := range channels {
		go func(ch <-chan int) {
			defer wg.Done()
			for n := range ch {
				out <- n
			}
		}(c)
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
