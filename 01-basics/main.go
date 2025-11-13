package main

import (
	"fmt"
	"math"
)

// Package-level variables (like class fields in Java)
var globalMessage = "Hello from global scope"

// Constants
const (
	Pi         = 3.14159
	MaxRetries = 3
)

func main() {
	fmt.Println("=== Go Basics for Java Developers ===\n")

	// 1. Variables and Types
	demonstrateVariables()

	// 2. Functions
	demonstrateFunctions()

	// 3. Pointers
	demonstratePointers()

	// 4. Arrays and Slices
	demonstrateSlices()

	// 5. Maps
	demonstrateMaps()

	fmt.Println("\n=== All examples completed! ===")
}

// 1. Variables and Types
func demonstrateVariables() {
	fmt.Println("--- 1. Variables and Types ---")

	// Different ways to declare variables
	var name string = "John Doe"
	var age int = 25
	var isStudent bool = true

	// Short declaration (type inferred) - most common in Go
	city := "New York"
	temperature := 72.5

	// Multiple declarations
	var (
		country    = "USA"
		population = 331_000_000 // underscores for readability
	)

	// Zero values (NOT null like Java!)
	var emptyString string // "" (empty string, not null)
	var emptyInt int       // 0
	var emptyBool bool     // false

	fmt.Printf("Name: %s, Age: %d, Student: %t\n", name, age, isStudent)
	fmt.Printf("City: %s, Temp: %.1f°F\n", city, temperature)
	fmt.Printf("Country: %s, Population: %d\n", country, population)
	fmt.Printf("Zero values - String: '%s', Int: %d, Bool: %t\n\n",
		emptyString, emptyInt, emptyBool)

	// Type conversion (explicit, unlike Java)
	var x int = 42
	var y float64 = float64(x) // Must explicitly convert
	var z uint = uint(x)
	fmt.Printf("Type conversion: int %d -> float64 %.1f -> uint %d\n\n", x, y, z)
}

// 2. Functions
func demonstrateFunctions() {
	fmt.Println("--- 2. Functions ---")

	// Simple function call
	sum := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", sum)

	// Multiple return values (very common pattern in Go)
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 2 = %.2f\n", result)
	}

	// Error case
	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error caught:", err)
	}

	// Named return values
	x, y := split(17)
	fmt.Printf("Split 17: %d, %d\n", x, y)

	// Variadic functions (like Java's varargs)
	total := sumAll(1, 2, 3, 4, 5)
	fmt.Printf("Sum of 1,2,3,4,5 = %d\n\n", total)
}

// Basic function - similar to Java static method
func add(a, b int) int {
	return a + b
}

// Multiple return values - idiomatic Go for error handling
// In Java you'd throw an exception, in Go you return an error
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("cannot divide by zero")
	}
	return a / b, nil
}

// Named return values - they're pre-declared
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // naked return - returns x and y
}

// Variadic function (like Java varargs)
func sumAll(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

// 3. Pointers
func demonstratePointers() {
	fmt.Println("--- 3. Pointers ---")

	// In Java, objects are references. In Go, use explicit pointers
	value := 42
	fmt.Printf("Original value: %d\n", value)

	// Get pointer with &
	ptr := &value
	fmt.Printf("Pointer address: %p\n", ptr)
	fmt.Printf("Value through pointer: %d\n", *ptr)

	// Modify through pointer
	*ptr = 100
	fmt.Printf("After modification: %d\n", value)

	// Pointers in functions - allows mutation
	increment(&value)
	fmt.Printf("After increment function: %d\n", value)

	// Compare with value passing
	x := 10
	noEffect(x)
	fmt.Printf("After noEffect function: %d (unchanged)\n\n", x)
}

// Pass by pointer - can modify original (like Java objects)
func increment(x *int) {
	*x = *x + 1
}

// Pass by value - cannot modify original (like Java primitives)
func noEffect(x int) {
	x = x + 1 // only modifies local copy
}

// 4. Slices (like ArrayList in Java)
func demonstrateSlices() {
	fmt.Println("--- 4. Slices (Dynamic Arrays) ---")

	// Create slice literal (like Java: new ArrayList<>(Arrays.asList(...)))
	fruits := []string{"apple", "banana", "cherry"}
	fmt.Printf("Fruits: %v\n", fruits)

	// Append (like ArrayList.add())
	fruits = append(fruits, "date", "elderberry")
	fmt.Printf("After append: %v\n", fruits)

	// Access by index
	fmt.Printf("First fruit: %s\n", fruits[0])

	// Slicing (creating subslices)
	subset := fruits[1:4] // indices 1, 2, 3 (end is exclusive)
	fmt.Printf("Subset [1:4]: %v\n", subset)

	// Make slice with capacity
	numbers := make([]int, 5)      // length 5, capacity 5, all zeros
	fmt.Printf("Numbers: %v, len=%d, cap=%d\n", numbers, len(numbers), cap(numbers))

	// Make with length 0, capacity 10
	buffer := make([]int, 0, 10)
	fmt.Printf("Buffer: %v, len=%d, cap=%d\n", buffer, len(buffer), cap(buffer))

	// Iterate over slice (like Java enhanced for-loop)
	fmt.Print("Iterating fruits: ")
	for index, fruit := range fruits {
		fmt.Printf("[%d:%s] ", index, fruit)
	}
	fmt.Println()

	// Iterate without index (use underscore to ignore)
	fmt.Print("Just values: ")
	for _, fruit := range fruits {
		fmt.Printf("%s ", fruit)
	}
	fmt.Println("\n")
}

// 5. Maps (like HashMap in Java)
func demonstrateMaps() {
	fmt.Println("--- 5. Maps (Hash Maps) ---")

	// Create map with make (like: new HashMap<>())
	ages := make(map[string]int)
	ages["Alice"] = 25
	ages["Bob"] = 30
	fmt.Printf("Ages: %v\n", ages)

	// Map literal (like Java's Map.of())
	scores := map[string]int{
		"Math":    95,
		"Science": 87,
		"History": 92,
	}
	fmt.Printf("Scores: %v\n", scores)

	// Access map
	mathScore := scores["Math"]
	fmt.Printf("Math score: %d\n", mathScore)

	// Check if key exists (important! Returns zero value if not found)
	score, exists := scores["English"]
	if exists {
		fmt.Printf("English score: %d\n", score)
	} else {
		fmt.Println("English score not found")
	}

	// Iterate over map
	fmt.Println("All scores:")
	for subject, score := range scores {
		fmt.Printf("  %s: %d\n", subject, score)
	}

	// Delete from map
	delete(scores, "History")
	fmt.Printf("After deleting History: %v\n", scores)

	// Nested maps (like Map<String, Map<String, Integer>> in Java)
	students := map[string]map[string]int{
		"Alice": {"Math": 95, "Science": 87},
		"Bob":   {"Math": 82, "Science": 91},
	}
	fmt.Printf("Alice's Math score: %d\n", students["Alice"]["Math"])
	fmt.Println()
}

// Bonus: Demonstrating common patterns

// Function that returns multiple values based on condition
func minMax(numbers []int) (min int, max int) {
	if len(numbers) == 0 {
		return 0, 0
	}

	min = numbers[0]
	max = numbers[0]

	for _, num := range numbers {
		if num < min {
			min = num
		}
		if num > max {
			max = num
		}
	}
	return
}

// Calculate statistics - demonstrating Go style
func calculateStats(values []float64) (mean, stddev float64) {
	if len(values) == 0 {
		return 0, 0
	}

	// Calculate mean
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	mean = sum / float64(len(values))

	// Calculate standard deviation
	variance := 0.0
	for _, v := range values {
		diff := v - mean
		variance += diff * diff
	}
	variance /= float64(len(values))
	stddev = math.Sqrt(variance)

	return
}
