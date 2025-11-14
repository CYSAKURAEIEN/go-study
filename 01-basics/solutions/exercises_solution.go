package main

import (
	"fmt"
)

/*
SOLUTIONS FOR MODULE 1: BASICS

These are sample solutions. Your implementation might differ slightly,
and that's okay! There are often multiple valid approaches in Go.
*/

func main() {
	fmt.Println("=== Module 1 Exercise Solutions ===\n")

	testExercise1()
	testExercise2()
	testExercise3()
	testExercise4()
	testExercise5()
	testCalculator()

	fmt.Println("\n=== All exercises completed! ===")
}

// ============================================================================
// EXERCISE 1 SOLUTION: Variables and Types
// ============================================================================

func testExercise1() {
	fmt.Println("--- Exercise 1: Variables ---")

	// Solution: Declare and initialize variables
	name := "Alice Johnson"
	age := 25
	height := 1.68
	isStudent := true

	// Print formatted output
	fmt.Printf("Name: %s\n", name)
	fmt.Printf("Age: %d years old\n", age)
	fmt.Printf("Height: %.2f meters\n", height)
	fmt.Printf("Student: %t\n", isStudent)

	// Alternative: Print all in one line
	fmt.Printf("\nProfile: %s, %d years, %.2fm, Student: %t\n", name, age, height, isStudent)

	fmt.Println()
}

// ============================================================================
// EXERCISE 2 SOLUTION: Functions with Multiple Return Values
// ============================================================================

func calculate(a, b int) (sum, difference, product int) {
	sum = a + b
	difference = a - b
	product = a * b
	return // naked return - returns named values
}

// Alternative solution without named returns:
func calculateAlt(a, b int) (int, int, int) {
	return a + b, a - b, a * b
}

func testExercise2() {
	fmt.Println("--- Exercise 2: Functions ---")

	s, d, p := calculate(10, 3)
	fmt.Printf("calculate(10, 3):\n")
	fmt.Printf("  Sum: %d\n", s)
	fmt.Printf("  Difference: %d\n", d)
	fmt.Printf("  Product: %d\n", p)

	// Testing alternative solution
	s2, d2, p2 := calculateAlt(20, 5)
	fmt.Printf("\ncalculateAlt(20, 5):\n")
	fmt.Printf("  Sum: %d, Difference: %d, Product: %d\n", s2, d2, p2)

	fmt.Println()
}

// ============================================================================
// EXERCISE 3 SOLUTION: Slices
// ============================================================================

func filterEven(numbers []int) []int {
	// Create empty slice to store results
	evens := []int{}

	// Iterate through input slice
	for _, num := range numbers {
		// Check if number is even (divisible by 2)
		if num%2 == 0 {
			evens = append(evens, num)
		}
	}

	return evens
}

// Alternative solution: pre-allocate capacity for efficiency
func filterEvenOptimized(numbers []int) []int {
	evens := make([]int, 0, len(numbers)/2) // estimate half will be even

	for _, num := range numbers {
		if num%2 == 0 {
			evens = append(evens, num)
		}
	}

	return evens
}

func testExercise3() {
	fmt.Println("--- Exercise 3: Slices ---")

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filterEven(numbers)

	fmt.Printf("Original: %v\n", numbers)
	fmt.Printf("Evens: %v\n", evens)

	// Test with different input
	test2 := []int{15, 22, 37, 44, 51, 68}
	evens2 := filterEven(test2)
	fmt.Printf("Input: %v -> Evens: %v\n", test2, evens2)

	fmt.Println()
}

// ============================================================================
// EXERCISE 4 SOLUTION: Maps
// ============================================================================

func countWords(words []string) map[string]int {
	// Create empty map
	counts := make(map[string]int)

	// Iterate through words
	for _, word := range words {
		// Increment count (zero value is 0, so this works for first occurrence)
		counts[word]++
	}

	return counts
}

// Alternative: with existence check (more explicit)
func countWordsExplicit(words []string) map[string]int {
	counts := make(map[string]int)

	for _, word := range words {
		if count, exists := counts[word]; exists {
			counts[word] = count + 1
		} else {
			counts[word] = 1
		}
	}

	return counts
}

func testExercise4() {
	fmt.Println("--- Exercise 4: Maps ---")

	words := []string{"go", "java", "python", "go", "java", "go"}
	counts := countWords(words)

	fmt.Printf("Words: %v\n", words)
	fmt.Printf("Counts: %v\n", counts)

	// Print in a formatted way
	fmt.Println("\nDetailed counts:")
	for word, count := range counts {
		fmt.Printf("  %s: %d\n", word, count)
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 5 SOLUTION: Pointers
// ============================================================================

func swap(a, b *int) {
	// Store the value of a in temp
	temp := *a
	// Put b's value into a
	*a = *b
	// Put temp (original a) into b
	*b = temp
}

// Alternative: using Go's multiple assignment
func swapAlt(a, b *int) {
	*a, *b = *b, *a
}

func testExercise5() {
	fmt.Println("--- Exercise 5: Pointers ---")

	x, y := 10, 20
	fmt.Printf("Before swap: x=%d, y=%d\n", x, y)

	swap(&x, &y)
	fmt.Printf("After swap: x=%d, y=%d\n", x, y)

	// Test alternative
	a, b := 100, 200
	fmt.Printf("\nBefore swapAlt: a=%d, b=%d\n", a, b)
	swapAlt(&a, &b)
	fmt.Printf("After swapAlt: a=%d, b=%d\n", a, b)

	fmt.Println()
}

// ============================================================================
// BONUS SOLUTION: Calculator
// ============================================================================

func calculator(a, b float64, operation string) (float64, error) {
	switch operation {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, fmt.Errorf("division by zero")
		}
		return a / b, nil
	default:
		return 0, fmt.Errorf("invalid operation: %s (use +, -, *, /)", operation)
	}
}

func testCalculator() {
	fmt.Println("--- Bonus: Calculator ---")

	// Test all operations
	operations := []string{"+", "-", "*", "/"}
	a, b := 10.0, 5.0

	for _, op := range operations {
		result, err := calculator(a, b, op)
		if err != nil {
			fmt.Printf("%.1f %s %.1f = Error: %v\n", a, op, b, err)
		} else {
			fmt.Printf("%.1f %s %.1f = %.2f\n", a, op, b, result)
		}
	}

	// Test error cases
	fmt.Println("\nError cases:")

	// Division by zero
	_, err := calculator(10, 0, "/")
	fmt.Printf("10 / 0 = Error: %v\n", err)

	// Invalid operation
	_, err = calculator(10, 5, "%")
	fmt.Printf("10 %% 5 = Error: %v\n", err)

	fmt.Println()
}

/*
KEY TAKEAWAYS FROM SOLUTIONS:

1. VARIABLES & TYPES
   - Short declaration := is most common inside functions
   - Use Printf with format verbs (%d, %s, %f, %t, %v)

2. FUNCTIONS
   - Named return values make code self-documenting
   - Multiple returns are idiomatic (especially value, error)

3. SLICES
   - Always initialize before use (even empty: []int{})
   - append() is the way to add elements
   - Range loops are clean and common

4. MAPS
   - Maps return zero value for missing keys
   - Use make() to create maps
   - The ++ operator works great for counting

5. POINTERS
   - Use & to get address, * to dereference
   - Pointers allow function to modify caller's variables
   - Go's multiple assignment makes swaps elegant

6. ERROR HANDLING
   - Return errors, don't panic
   - Use fmt.Errorf() to create error messages
   - Check errors with if err != nil pattern

PATTERNS YOU'LL SEE OFTEN:

// Error handling pattern
result, err := someFunction()
if err != nil {
    // handle error
    return err
}
// use result

// Checking map existence
if value, exists := myMap[key]; exists {
    // use value
}

// Range loops
for index, value := range slice {
    // process
}

// Switch without fall-through (default behavior)
switch value {
case "a":
    // automatically breaks
case "b":
    // also breaks
}

COMMON GOTCHAS SOLVED:

1. "declared and not used" - Remove or use underscore:
   for _, value := range items  // ignore index

2. Map returns zero value - Always check existence when it matters:
   value, exists := map[key]

3. Slice nil vs empty - Both are valid:
   var slice []int     // nil
   slice := []int{}    // empty but not nil
   Both work with append!

4. Integer division truncates:
   5 / 2 = 2           // integer division
   5.0 / 2.0 = 2.5     // float division

Keep practicing! These patterns will become second nature.
*/
