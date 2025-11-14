package main

import (
	"fmt"
)

/*
EXERCISES FOR MODULE 1: BASICS

Complete the TODO sections below. Run with: go run exercises.go
Check solutions in: solutions/exercises_solution.go

Tips:
- Start simple, test often
- Use fmt.Printf for debugging
- Remember: Go is statically typed
- Unused variables are compile errors - comment them out if needed
*/

func main() {
	fmt.Println("=== Module 1 Exercises ===\n")

	// Exercise 1
	testExercise1()

	// Exercise 2
	testExercise2()

	// Exercise 3
	testExercise3()

	// Exercise 4
	testExercise4()

	// Exercise 5
	testExercise5()

	fmt.Println("\n=== Exercises completed! ===")
}

// ============================================================================
// EXERCISE 1: Variables and Types
// ============================================================================
// TODO: Declare variables for a person:
// - name (string): your name
// - age (int): your age
// - height (float64): your height in meters
// - isStudent (bool): whether you're a student
// Print them in a formatted way

func testExercise1() {
	fmt.Println("--- Exercise 1: Variables ---")

	// TODO: Your code here
	// Example:
	// name := "Your Name"
	// ...

	fmt.Println("TODO: Complete Exercise 1")
	fmt.Println()
}

// ============================================================================
// EXERCISE 2: Functions with Multiple Return Values
// ============================================================================
// TODO: Implement a function that takes two integers and returns:
// - their sum
// - their difference (a - b)
// - their product
// All as separate return values

func calculate(a, b int) (sum, difference, product int) {
	// TODO: Implement this function
	return 0, 0, 0 // Replace this
}

func testExercise2() {
	fmt.Println("--- Exercise 2: Functions ---")

	s, d, p := calculate(10, 3)
	fmt.Printf("Sum: %d, Difference: %d, Product: %d\n", s, d, p)
	// Expected output: Sum: 13, Difference: 7, Product: 30

	fmt.Println()
}

// ============================================================================
// EXERCISE 3: Slices
// ============================================================================
// TODO: Create a function that:
// 1. Takes a slice of integers
// 2. Returns a new slice containing only the even numbers
// Hint: Use append() and the modulo operator %

func filterEven(numbers []int) []int {
	// TODO: Implement this function
	return nil
}

func testExercise3() {
	fmt.Println("--- Exercise 3: Slices ---")

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filterEven(numbers)
	fmt.Printf("Original: %v\n", numbers)
	fmt.Printf("Evens: %v\n", evens)
	// Expected: [2 4 6 8 10]

	fmt.Println()
}

// ============================================================================
// EXERCISE 4: Maps
// ============================================================================
// TODO: Create a function that counts how many times each word appears
// Example: ["apple", "banana", "apple"] -> {"apple": 2, "banana": 1}

func countWords(words []string) map[string]int {
	// TODO: Implement this function
	return nil
}

func testExercise4() {
	fmt.Println("--- Exercise 4: Maps ---")

	words := []string{"go", "java", "python", "go", "java", "go"}
	counts := countWords(words)
	fmt.Printf("Word counts: %v\n", counts)
	// Expected: map[go:3 java:2 python:1]

	fmt.Println()
}

// ============================================================================
// EXERCISE 5: Pointers
// ============================================================================
// TODO: Implement a function that swaps two integers using pointers
// In Java, you can't do this with primitives - but Go pointers allow it!

func swap(a, b *int) {
	// TODO: Implement this function
	// Hint: You'll need a temporary variable
}

func testExercise5() {
	fmt.Println("--- Exercise 5: Pointers ---")

	x, y := 10, 20
	fmt.Printf("Before swap: x=%d, y=%d\n", x, y)

	swap(&x, &y)

	fmt.Printf("After swap: x=%d, y=%d\n", x, y)
	// Expected: x=20, y=10

	fmt.Println()
}

// ============================================================================
// BONUS CHALLENGE: Build a Simple Calculator
// ============================================================================
// TODO: Implement a calculator function that:
// - Takes two numbers and an operation string (+, -, *, /)
// - Returns the result and an error if operation is invalid or division by zero
// This combines: functions, multiple returns, error handling, and switch

func calculator(a, b float64, operation string) (float64, error) {
	// TODO: Implement this function
	// Hints:
	// - Use a switch statement on operation
	// - Return fmt.Errorf("message") for errors
	// - Return result, nil for success

	return 0, fmt.Errorf("not implemented")
}

func testCalculator() {
	fmt.Println("--- Bonus: Calculator ---")

	result, err := calculator(10, 5, "+")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 + 5 = %.2f\n", result)
	}

	result, err = calculator(10, 0, "/")
	if err != nil {
		fmt.Println("Error:", err) // Should print division by zero error
	}

	fmt.Println()
}

/*
LEARNING CHECKLIST:

After completing these exercises, you should understand:
☐ How to declare variables (var vs :=)
☐ Go's basic types and zero values
☐ Functions with multiple return values
☐ How to work with slices (append, iterate)
☐ How to use maps (create, access, check existence)
☐ Pointers and when to use them
☐ The difference between pass-by-value and pass-by-pointer

Common Mistakes to Avoid:
1. Forgetting that unused variables are compile errors
2. Not checking if a map key exists before using the value
3. Trying to append to a nil slice (it works! Go handles it)
4. Confusing := with = (use := for declaration, = for assignment)
5. Returning errors as strings instead of error type

Next Steps:
- Compare your solutions with solutions/exercises_solution.go
- Experiment with the code - break it and fix it
- Try the Bonus Challenge
- Move on to Module 2: Control Structures & Error Handling
*/
