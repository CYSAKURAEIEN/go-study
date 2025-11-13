package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("=== Control Structures & Error Handling ===\n")

	// 1. If/Else
	demonstrateIfElse()

	// 2. Switch
	demonstrateSwitch()

	// 3. Loops
	demonstrateLoops()

	// 4. Defer
	demonstrateDefer()

	// 5. Error Handling
	demonstrateErrorHandling()

	// 6. Panic and Recover
	demonstratePanicRecover()

	fmt.Println("\n=== All examples completed! ===")
}

// 1. If/Else Statements
func demonstrateIfElse() {
	fmt.Println("--- 1. If/Else Statements ---")

	// Basic if/else (no parentheses needed!)
	age := 25
	if age >= 18 {
		fmt.Println("You are an adult")
	} else {
		fmt.Println("You are a minor")
	}

	// If with initialization statement (variable scoped to if block)
	if remainder := 10 % 3; remainder == 0 {
		fmt.Println("10 is divisible by 3")
	} else {
		fmt.Printf("10 mod 3 = %d\n", remainder)
	}
	// remainder is not accessible here

	// Chained if-else
	score := 85
	var grade string
	if score >= 90 {
		grade = "A"
	} else if score >= 80 {
		grade = "B"
	} else if score >= 70 {
		grade = "C"
	} else if score >= 60 {
		grade = "D"
	} else {
		grade = "F"
	}
	fmt.Printf("Score %d = Grade %s\n", score, grade)

	// Common pattern: early return
	checkEligibility := func(age int) string {
		if age < 18 {
			return "Not eligible: too young"
		}
		if age > 65 {
			return "Not eligible: too old"
		}
		return "Eligible"
	}
	fmt.Println(checkEligibility(30))

	fmt.Println()
}

// 2. Switch Statements
func demonstrateSwitch() {
	fmt.Println("--- 2. Switch Statements ---")

	// Basic switch (no break needed!)
	day := "Tuesday"
	switch day {
	case "Monday":
		fmt.Println("Start of work week")
	case "Tuesday", "Wednesday", "Thursday": // Multiple values
		fmt.Println("Mid week")
	case "Friday":
		fmt.Println("TGIF!")
	case "Saturday", "Sunday":
		fmt.Println("Weekend!")
	default:
		fmt.Println("Invalid day")
	}

	// Switch without condition (like if-else chain)
	temperature := 75
	switch {
	case temperature < 32:
		fmt.Println("Freezing")
	case temperature < 60:
		fmt.Println("Cold")
	case temperature < 80:
		fmt.Println("Pleasant")
	case temperature < 100:
		fmt.Println("Hot")
	default:
		fmt.Println("Very hot")
	}

	// Switch with initialization
	switch hour := time.Now().Hour(); {
	case hour < 12:
		fmt.Println("Good morning!")
	case hour < 18:
		fmt.Println("Good afternoon!")
	default:
		fmt.Println("Good evening!")
	}

	// Type switch (you'll learn more about interfaces in Module 3)
	var value interface{} = 42
	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d\n", v)
	case string:
		fmt.Printf("String: %s\n", v)
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}

	fmt.Println()
}

// 3. Loops
func demonstrateLoops() {
	fmt.Println("--- 3. Loops ---")

	// Traditional for loop (like Java)
	fmt.Print("Traditional for: ")
	for i := 0; i < 5; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// While-style loop (no while keyword in Go!)
	fmt.Print("While-style: ")
	count := 0
	for count < 5 {
		fmt.Print(count, " ")
		count++
	}
	fmt.Println()

	// Infinite loop with break
	fmt.Print("Infinite with break: ")
	n := 0
	for {
		if n >= 5 {
			break
		}
		fmt.Print(n, " ")
		n++
	}
	fmt.Println()

	// Range over slice (like Java's enhanced for)
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Println("Range over slice:")
	for index, fruit := range fruits {
		fmt.Printf("  [%d] %s\n", index, fruit)
	}

	// Range without index
	fmt.Print("Values only: ")
	for _, fruit := range fruits {
		fmt.Print(fruit, " ")
	}
	fmt.Println()

	// Range over map
	ages := map[string]int{"Alice": 25, "Bob": 30, "Charlie": 35}
	fmt.Println("Range over map:")
	for name, age := range ages {
		fmt.Printf("  %s: %d\n", name, age)
	}

	// Continue and break
	fmt.Print("Even numbers (using continue): ")
	for i := 0; i < 10; i++ {
		if i%2 != 0 {
			continue // Skip odd numbers
		}
		fmt.Print(i, " ")
	}
	fmt.Println()

	// Nested loops with labels
	fmt.Println("Nested loops with label:")
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			fmt.Printf("  (%d,%d)", i, j)
			if i*j > 2 {
				fmt.Println(" - breaking outer")
				break outer // Break out of both loops
			}
		}
		fmt.Println()
	}

	fmt.Println()
}

// 4. Defer
func demonstrateDefer() {
	fmt.Println("--- 4. Defer ---")

	// Basic defer - executes when function returns
	fmt.Println("Start")
	defer fmt.Println("Deferred: This executes last!")
	fmt.Println("Middle")
	fmt.Println("End")

	// Multiple defers - LIFO order (Last In, First Out)
	fmt.Println("\nMultiple defers (LIFO):")
	defer fmt.Println("  Defer 1")
	defer fmt.Println("  Defer 2")
	defer fmt.Println("  Defer 3")
	fmt.Println("  Regular execution")

	// Defer with arguments evaluated immediately
	x := 10
	defer fmt.Printf("\nDefer sees x = %d (captured at defer time)\n", x)
	x = 20
	fmt.Printf("x is now %d\n", x)

	// Common pattern: cleanup with defer
	deferForCleanup()

	fmt.Println()
}

func deferForCleanup() {
	fmt.Println("\nDefer for cleanup pattern:")

	// Simulating resource management
	resource := acquireResource()
	defer releaseResource(resource) // Guaranteed to run
	fmt.Println("  Using resource...")
	// Even if we return early or panic, defer executes
}

func acquireResource() string {
	fmt.Println("  Resource acquired")
	return "resource-handle"
}

func releaseResource(r string) {
	fmt.Printf("  Resource released: %s\n", r)
}

// 5. Error Handling
func demonstrateErrorHandling() {
	fmt.Println("--- 5. Error Handling (The Go Way) ---")

	// Basic error handling
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// Error case
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Expected error:", err)
	}

	// Wrapping errors (adding context)
	err = processData(0)
	if err != nil {
		fmt.Println("Process error:", err)
	}

	// Custom errors
	user := User{Name: "", Age: 15}
	err = validateUser(user)
	if err != nil {
		fmt.Println("Validation error:", err)
	}

	// Working with custom error types
	user2 := User{Name: "John", Age: -5}
	err = validateUser(user2)
	if err != nil {
		// Type assertion to get specific error
		if valErr, ok := err.(*ValidationError); ok {
			fmt.Printf("Field '%s' failed validation: %s\n", valErr.Field, valErr.Message)
		}
	}

	fmt.Println()
}

// Simple function returning error
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// Wrapping errors for context
func processData(id int) error {
	err := fetchData(id)
	if err != nil {
		// Wrap error with context using %w verb
		return fmt.Errorf("processData failed for id %d: %w", id, err)
	}
	return nil
}

func fetchData(id int) error {
	if id == 0 {
		return errors.New("invalid id")
	}
	return nil
}

// Custom error type
type ValidationError struct {
	Field   string
	Message string
}

// Implement the error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error on %s: %s", e.Field, e.Message)
}

// User struct
type User struct {
	Name string
	Age  int
}

// Function that returns custom error
func validateUser(u User) error {
	if u.Name == "" {
		return &ValidationError{Field: "Name", Message: "cannot be empty"}
	}
	if u.Age < 0 {
		return &ValidationError{Field: "Age", Message: "cannot be negative"}
	}
	if u.Age < 18 {
		return errors.New("user must be 18 or older")
	}
	return nil
}

// 6. Panic and Recover
func demonstratePanicRecover() {
	fmt.Println("--- 6. Panic and Recover ---")

	// Recover from panic
	fmt.Println("Calling function that panics...")
	safePanicExample()
	fmt.Println("Program continues after recovery!")

	// Showing defer order with panic
	fmt.Println("\nDefer with panic:")
	deferWithPanic()

	fmt.Println()
}

func safePanicExample() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("Recovered from panic: %v\n", r)
		}
	}()

	fmt.Println("About to panic...")
	panic("something went wrong!")
	fmt.Println("This will never print")
}

func deferWithPanic() {
	defer fmt.Println("  Defer 1 (runs even with panic)")
	defer fmt.Println("  Defer 2 (runs even with panic)")

	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  Recovered in defer: %v\n", r)
		}
	}()

	defer fmt.Println("  Defer 3 (runs before recover)")

	fmt.Println("  Before panic")
	panic("test panic")
}

// Bonus: Real-world examples

// File processing with proper error handling
func processFile(filename string) error {
	// Simulate file operations
	if filename == "" {
		return errors.New("filename cannot be empty")
	}

	// In real code, you'd open the file
	// file, err := os.Open(filename)
	// if err != nil {
	//     return fmt.Errorf("failed to open %s: %w", filename, err)
	// }
	// defer file.Close()

	fmt.Printf("Processing file: %s\n", filename)
	return nil
}

// Retry pattern with error handling
func retryOperation(maxRetries int) error {
	for i := 0; i < maxRetries; i++ {
		err := unreliableOperation()
		if err == nil {
			fmt.Println("Operation succeeded!")
			return nil
		}

		fmt.Printf("Attempt %d failed: %v\n", i+1, err)

		if i < maxRetries-1 {
			time.Sleep(time.Second)
		}
	}

	return fmt.Errorf("operation failed after %d retries", maxRetries)
}

func unreliableOperation() error {
	// Simulate random failure
	if rand.Intn(3) == 0 {
		return nil
	}
	return errors.New("random failure")
}

// Guard clause pattern
func calculateDiscount(price float64, customerType string) (float64, error) {
	// Guard clauses - fail fast
	if price < 0 {
		return 0, errors.New("price cannot be negative")
	}

	if customerType == "" {
		return 0, errors.New("customer type required")
	}

	// Happy path
	switch customerType {
	case "premium":
		return price * 0.8, nil // 20% discount
	case "regular":
		return price * 0.95, nil // 5% discount
	default:
		return price, nil // No discount
	}
}
