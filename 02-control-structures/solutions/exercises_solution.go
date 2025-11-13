package main

import (
	"fmt"
)

func main() {
	fmt.Println("=== Module 2 Exercise Solutions ===\n")

	testExercise1()
	testExercise2()
	testExercise3()
	testExercise4()
	testExercise5()
	testBonus()

	fmt.Println("\n=== All exercises completed! ===")
}

// ============================================================================
// EXERCISE 1 SOLUTION: FizzBuzz with Switch
// ============================================================================

func fizzBuzz(n int) string {
	switch {
	case n%15 == 0: // Divisible by both 3 and 5
		return "FizzBuzz"
	case n%3 == 0:
		return "Fizz"
	case n%5 == 0:
		return "Buzz"
	default:
		return fmt.Sprintf("%d", n)
	}
}

// Alternative solution using if-else
func fizzBuzzAlt(n int) string {
	if n%15 == 0 {
		return "FizzBuzz"
	} else if n%3 == 0 {
		return "Fizz"
	} else if n%5 == 0 {
		return "Buzz"
	}
	return fmt.Sprintf("%d", n)
}

func testExercise1() {
	fmt.Println("--- Exercise 1: FizzBuzz ---")

	for i := 1; i <= 15; i++ {
		fmt.Printf("fizzBuzz(%d) = %s\n", i, fizzBuzz(i))
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 2 SOLUTION: Find First Negative
// ============================================================================

func findFirstNegative(numbers []int) int {
	for index, num := range numbers {
		if num < 0 {
			return index
		}
	}
	return -1
}

// Alternative with explicit break
func findFirstNegativeAlt(numbers []int) int {
	result := -1
	for i, num := range numbers {
		if num < 0 {
			result = i
			break
		}
	}
	return result
}

func testExercise2() {
	fmt.Println("--- Exercise 2: Find First Negative ---")

	tests := [][]int{
		{1, 2, -3, 4, -5},
		{1, 2, 3, 4, 5},
		{-1, 2, 3},
		{},
	}

	for _, test := range tests {
		idx := findFirstNegative(test)
		if idx == -1 {
			fmt.Printf("%v: No negative found\n", test)
		} else {
			fmt.Printf("%v: First negative at index %d (value: %d)\n", test, idx, test[idx])
		}
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 3 SOLUTION: Safe Division
// ============================================================================

func safeDivide(a, b int) (float64, error) {
	// Check for division by zero
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}

	// Calculate result
	result := float64(a) / float64(b)

	// Check for overflow
	if result > 1000000 {
		return 0, fmt.Errorf("result too large: %.2f exceeds limit of 1000000", result)
	}

	return result, nil
}

func testExercise3() {
	fmt.Println("--- Exercise 3: Safe Division ---")

	testCases := []struct {
		a, b int
	}{
		{10, 2},
		{10, 0},
		{1000000, 1},
		{2000000, 1},
		{15, 3},
		{100, 4},
	}

	for _, tc := range testCases {
		result, err := safeDivide(tc.a, tc.b)
		if err != nil {
			fmt.Printf("%d / %d = Error: %v\n", tc.a, tc.b, err)
		} else {
			fmt.Printf("%d / %d = %.2f\n", tc.a, tc.b, result)
		}
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 4 SOLUTION: Grade Calculator
// ============================================================================

func calculateGrade(score int) (string, error) {
	// Validate input
	if score < 0 || score > 100 {
		return "", fmt.Errorf("score %d is out of range (must be 0-100)", score)
	}

	// Calculate grade
	switch {
	case score >= 90:
		return "A", nil
	case score >= 80:
		return "B", nil
	case score >= 70:
		return "C", nil
	case score >= 60:
		return "D", nil
	default:
		return "F", nil
	}
}

// Alternative using if-else
func calculateGradeAlt(score int) (string, error) {
	if score < 0 || score > 100 {
		return "", fmt.Errorf("invalid score: %d", score)
	}

	if score >= 90 {
		return "A", nil
	}
	if score >= 80 {
		return "B", nil
	}
	if score >= 70 {
		return "C", nil
	}
	if score >= 60 {
		return "D", nil
	}
	return "F", nil
}

func testExercise4() {
	fmt.Println("--- Exercise 4: Grade Calculator ---")

	scores := []int{95, 85, 75, 65, 55, 0, 100, -10, 105}

	for _, score := range scores {
		grade, err := calculateGrade(score)
		if err != nil {
			fmt.Printf("Score %3d: Error - %v\n", score, err)
		} else {
			fmt.Printf("Score %3d: Grade %s\n", score, grade)
		}
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 5 SOLUTION: Sum Until Error
// ============================================================================

func sumUntilNegative(numbers []int) (int, error) {
	defer fmt.Println("  Calculation complete")

	sum := 0
	for index, num := range numbers {
		if num < 0 {
			return sum, fmt.Errorf("negative number %d found at index %d", num, index)
		}
		sum += num
	}

	return sum, nil
}

func testExercise5() {
	fmt.Println("--- Exercise 5: Sum Until Error ---")

	tests := [][]int{
		{1, 2, 3, 4, 5},
		{1, 2, -3, 4, 5},
		{10, 20, 30},
		{-1},
	}

	for _, test := range tests {
		fmt.Printf("Processing %v:\n", test)
		sum, err := sumUntilNegative(test)
		if err != nil {
			fmt.Printf("  Sum so far: %d, Error: %v\n", sum, err)
		} else {
			fmt.Printf("  Total sum: %d\n", sum)
		}
	}

	fmt.Println()
}

// ============================================================================
// BONUS SOLUTION: Custom Error Type
// ============================================================================

type RangeError struct {
	Value int
	Min   int
	Max   int
}

func (e *RangeError) Error() string {
	return fmt.Sprintf("value %d out of range [%d, %d]", e.Value, e.Min, e.Max)
}

func validateAge(age int) error {
	const minAge = 18
	const maxAge = 120

	if age < minAge || age > maxAge {
		return &RangeError{
			Value: age,
			Min:   minAge,
			Max:   maxAge,
		}
	}

	return nil
}

func testBonus() {
	fmt.Println("--- Bonus: Custom Error Type ---")

	ages := []int{25, 15, 150, 18, 120, 121, 17, 65}

	for _, age := range ages {
		err := validateAge(age)
		if err != nil {
			// Can check error type
			if rangeErr, ok := err.(*RangeError); ok {
				fmt.Printf("Age %d: Invalid - %v (expected %d-%d)\n",
					age, rangeErr, rangeErr.Min, rangeErr.Max)
			}
		} else {
			fmt.Printf("Age %d: Valid\n", age)
		}
	}

	fmt.Println()
}

/*
KEY TAKEAWAYS FROM SOLUTIONS:

1. FIZZBUZZ WITH SWITCH
   - Check combined condition first (n%15)
   - switch with no condition is like if-else chain
   - No break needed - switch doesn't fall through by default

2. FIND FIRST NEGATIVE
   - Range loop is clean: for index, value := range slice
   - Early return is idiomatic in Go
   - Return -1 for "not found" is a common pattern

3. SAFE DIVISION
   - Check all error conditions first (guard clauses)
   - Convert to float64 for accurate division
   - Return descriptive errors with fmt.Errorf

4. GRADE CALCULATOR
   - Validate input before processing
   - Both switch and if-else work well
   - Named return values can improve readability

5. SUM UNTIL ERROR
   - defer runs even when returning error
   - Include context in error messages (index, value)
   - Defer is perfect for cleanup/logging

6. CUSTOM ERROR TYPE
   - Define struct and implement Error() method
   - Use pointer receiver for Error() method
   - Can use type assertion to check error type

COMMON PATTERNS DEMONSTRATED:

Pattern 1: Guard Clauses
func doSomething(input int) error {
    if input < 0 {
        return errors.New("input must be positive")
    }
    // happy path continues
}

Pattern 2: Error with Context
return fmt.Errorf("operation failed at index %d: %w", index, err)

Pattern 3: Defer for Cleanup
func process() error {
    defer cleanup()
    // processing logic
}

Pattern 4: Type Assertion for Custom Errors
if customErr, ok := err.(*CustomError); ok {
    // handle specific error type
}

COMPARISON WITH JAVA:

Java:
try {
    int result = divide(10, 0);
} catch (ArithmeticException e) {
    System.out.println("Error: " + e.getMessage());
} finally {
    cleanup();
}

Go:
result, err := divide(10, 0)
if err != nil {
    fmt.Println("Error:", err)
}
defer cleanup() // Runs at function end

BEST PRACTICES:

1. Always check errors immediately after the call
2. Provide context when returning errors
3. Use defer for cleanup (files, connections, etc.)
4. Keep error messages lowercase and concise
5. Don't panic for normal errors - return them
6. Use custom error types when you need rich error data
7. Guard clauses make code more readable

ANTI-PATTERNS TO AVOID:

❌ Ignoring errors: result, _ := riskyOperation()
❌ Panicking for normal errors: if err != nil { panic(err) }
❌ Not adding context: return err (too generic)
❌ Using exceptions thinking: no try-catch in Go!
❌ Forgetting defer runs at function end, not block end

Keep practicing these patterns!
*/
