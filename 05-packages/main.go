package main

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// This demonstrates using Go's standard library packages
// For creating your own packages, see the mathutil/ subdirectory

func main() {
	fmt.Println("=== Go Packages & Standard Library ===\n")

	demonstrateFmt()
	demonstrateStrings()
	demonstrateMath()
	demonstrateTime()

	fmt.Println("\n=== To create your own package: ===")
	fmt.Println("1. Create subdirectory: mkdir mathutil")
	fmt.Println("2. Create file: mathutil/mathutil.go")
	fmt.Println("3. Add: package mathutil")
	fmt.Println("4. Import: import \"yourmodule/mathutil\"")
	fmt.Println("5. See example in mathutil/ directory")
}

func demonstrateFmt() {
	fmt.Println("--- fmt Package (Formatted I/O) ---")

	// Printf - formatted output
	name := "Alice"
	age := 25
	fmt.Printf("Name: %s, Age: %d\n", name, age)

	// Sprintf - format to string
	message := fmt.Sprintf("Hello, %s!", name)
	fmt.Println(message)

	// Common format verbs:
	// %v - value in default format
	// %+v - value with field names (structs)
	// %T - type
	// %t - bool
	// %d - int
	// %f - float
	// %s - string
	// %p - pointer

	fmt.Println()
}

func demonstrateStrings() {
	fmt.Println("--- strings Package ---")

	s := "Hello, Go World!"

	// Common operations
	fmt.Println("Contains 'Go':", strings.Contains(s, "Go"))
	fmt.Println("HasPrefix 'Hello':", strings.HasPrefix(s, "Hello"))
	fmt.Println("Index of 'Go':", strings.Index(s, "Go"))
	fmt.Println("ToUpper:", strings.ToUpper(s))
	fmt.Println("ToLower:", strings.ToLower(s))
	fmt.Println("Replace:", strings.Replace(s, "Go", "Golang", 1))

	// Split and Join
	parts := strings.Split("a,b,c,d", ",")
	fmt.Println("Split:", parts)
	joined := strings.Join(parts, "-")
	fmt.Println("Join:", joined)

	// Trim
	fmt.Println("Trim:", strings.TrimSpace("  hello  "))

	fmt.Println()
}

func demonstrateMath() {
	fmt.Println("--- math Package ---")

	// Constants
	fmt.Println("Pi:", math.Pi)
	fmt.Println("E:", math.E)

	// Common functions
	fmt.Println("Abs(-5):", math.Abs(-5))
	fmt.Println("Sqrt(16):", math.Sqrt(16))
	fmt.Println("Pow(2, 8):", math.Pow(2, 8))
	fmt.Println("Max(10, 20):", math.Max(10, 20))
	fmt.Println("Min(10, 20):", math.Min(10, 20))
	fmt.Println("Round(3.7):", math.Round(3.7))
	fmt.Println("Floor(3.7):", math.Floor(3.7))
	fmt.Println("Ceil(3.2):", math.Ceil(3.2))

	fmt.Println()
}

func demonstrateTime() {
	fmt.Println("--- time Package ---")

	// Current time
	now := time.Now()
	fmt.Println("Now:", now)
	fmt.Println("Year:", now.Year())
	fmt.Println("Month:", now.Month())
	fmt.Println("Day:", now.Day())

	// Format time
	fmt.Println("Formatted:", now.Format("2006-01-02 15:04:05"))
	fmt.Println("RFC3339:", now.Format(time.RFC3339))

	// Parse time
	t, _ := time.Parse("2006-01-02", "2024-12-25")
	fmt.Println("Parsed:", t)

	// Duration
	duration := 5 * time.Second
	fmt.Println("Duration:", duration)

	// Time arithmetic
	future := now.Add(24 * time.Hour)
	fmt.Println("Tomorrow:", future.Format("2006-01-02"))

	fmt.Println()
}

/*
USEFUL STANDARD LIBRARY PACKAGES:

- fmt: Formatted I/O
- strings: String manipulation
- strconv: String conversions
- math: Mathematical functions
- time: Time and duration
- os: OS functionality
- io: I/O primitives
- bufio: Buffered I/O
- encoding/json: JSON encoding/decoding
- net/http: HTTP client and server
- database/sql: Database interface
- testing: Testing framework
- errors: Error handling
- context: Request cancellation

To use third-party packages:
1. go get github.com/package/name
2. import "github.com/package/name"
*/
