package main

import (
	"fmt"
)

/*
EXERCISES FOR MODULE 2: CONTROL STRUCTURES & ERROR HANDLING

Complete the TODO sections. Solutions in: solutions/exercises_solution.go
*/

func main() {
	fmt.Println("=== Module 2 Exercises ===\n")

	testExercise1()
	testExercise2()
	testExercise3()
	testExercise4()
	testExercise5()

	fmt.Println("\n=== Exercises completed! ===")
}

// ============================================================================
// EXERCISE 1: FizzBuzz with Switch
// ============================================================================
// TODO: Implement FizzBuzz using a switch statement
// Rules:
// - If divisible by 3 and 5: return "FizzBuzz"
// - If divisible by 3: return "Fizz"
// - If divisible by 5: return "Buzz"
// - Otherwise: return the number as string
// Hint: Use switch with no condition (switch { case...: })

func fizzBuzz(n int) string {
	// TODO: Implement using switch
	return ""
}

func testExercise1() {
	fmt.Println("--- Exercise 1: FizzBuzz ---")

	testCases := []int{1, 3, 5, 15, 7}
	for _, num := range testCases {
		fmt.Printf("fizzBuzz(%d) = %s\n", num, fizzBuzz(num))
	}
	// Expected: 1, Fizz, Buzz, FizzBuzz, 7

	fmt.Println()
}

// ============================================================================
// EXERCISE 2: Find First Negative (Using Loop Control)
// ============================================================================
// TODO: Find the index of the first negative number in a slice
// Return -1 if no negative number found
// Use break to exit early when found

func findFirstNegative(numbers []int) int {
	// TODO: Implement using for loop with break
	return -1
}

func testExercise2() {
	fmt.Println("--- Exercise 2: Find First Negative ---")

	test1 := []int{1, 2, -3, 4, -5}
	test2 := []int{1, 2, 3, 4, 5}

	fmt.Printf("Index of first negative in %v: %d\n", test1, findFirstNegative(test1))
	fmt.Printf("Index of first negative in %v: %d\n", test2, findFirstNegative(test2))
	// Expected: 2, -1

	fmt.Println()
}

// ============================================================================
// EXERCISE 3: Safe Division with Error Handling
// ============================================================================
// TODO: Implement a safe division function that:
// - Takes two integers
// - Returns float64 result and error
// - Returns error if dividing by zero
// - Returns error if result would overflow (a/b > 1000000)

func safeDivide(a, b int) (float64, error) {
	// TODO: Implement with proper error handling
	return 0, nil
}

func testExercise3() {
	fmt.Println("--- Exercise 3: Safe Division ---")

	testCases := []struct {
		a, b int
	}{
		{10, 2},
		{10, 0},
		{1000000, 1},
		{15, 3},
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
// EXERCISE 4: Grade Calculator with Multiple Conditions
// ============================================================================
// TODO: Implement a grade calculator that:
// - Takes a score (0-100)
// - Returns letter grade (A, B, C, D, F) and error
// - Returns error if score is out of range (< 0 or > 100)
// - A: 90-100, B: 80-89, C: 70-79, D: 60-69, F: 0-59
// Use if-else or switch - your choice!

func calculateGrade(score int) (string, error) {
	// TODO: Implement
	return "", nil
}

func testExercise4() {
	fmt.Println("--- Exercise 4: Grade Calculator ---")

	scores := []int{95, 85, 75, 65, 55, -10, 105}

	for _, score := range scores {
		grade, err := calculateGrade(score)
		if err != nil {
			fmt.Printf("Score %d: Error - %v\n", score, err)
		} else {
			fmt.Printf("Score %d: Grade %s\n", score, grade)
		}
	}

	fmt.Println()
}

// ============================================================================
// EXERCISE 5: Sum Until Error
// ============================================================================
// TODO: Implement a function that:
// - Takes a slice of numbers
// - Sums them until it encounters a negative number
// - Returns the sum and an error if negative found
// - Error should include the index where negative was found
// Use defer to print "Calculation complete" at the end

func sumUntilNegative(numbers []int) (int, error) {
	// TODO: Implement
	// Don't forget to use defer!
	return 0, nil
}

func testExercise5() {
	fmt.Println("--- Exercise 5: Sum Until Error ---")

	test1 := []int{1, 2, 3, 4, 5}
	test2 := []int{1, 2, -3, 4, 5}

	sum, err := sumUntilNegative(test1)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Sum of %v = %d\n", test1, sum)
	}

	sum, err = sumUntilNegative(test2)
	if err != nil {
		fmt.Printf("Error for %v: %v\n", test2, err)
	} else {
		fmt.Printf("Sum = %d\n", sum)
	}

	fmt.Println()
}

// ============================================================================
// BONUS: Custom Error Type
// ============================================================================
// TODO: Create a custom error type for out-of-range errors
// - Should have fields: Value, Min, Max
// - Implement Error() method
// - Create a function that validates age (18-120) using this error type

type RangeError struct {
	// TODO: Add fields
}

func (e *RangeError) Error() string {
	// TODO: Implement
	return ""
}

func validateAge(age int) error {
	// TODO: Implement using RangeError
	return nil
}

func testBonus() {
	fmt.Println("--- Bonus: Custom Error Type ---")

	ages := []int{25, 15, 150, 18, 120}

	for _, age := range ages {
		err := validateAge(age)
		if err != nil {
			fmt.Printf("Age %d: %v\n", age, err)
		} else {
			fmt.Printf("Age %d: Valid\n", age)
		}
	}

	fmt.Println()
}

/*
LEARNING CHECKLIST:

After completing these exercises, you should understand:
☐ How to use if statements without parentheses
☐ Switch statements (with and without conditions)
☐ For loops as the only loop construct
☐ Range loops over slices and maps
☐ break and continue in loops
☐ Defer for cleanup and guaranteed execution
☐ Error handling by returning error values
☐ Creating and returning errors
☐ Custom error types

KEY PATTERNS TO REMEMBER:

1. Error handling pattern:
   result, err := someFunc()
   if err != nil {
       return err  // or handle it
   }

2. Guard clauses:
   if invalid {
       return error
   }
   // happy path continues

3. Defer for cleanup:
   resource := acquire()
   defer release(resource)
   // use resource

4. Switch without condition:
   switch {
   case condition1:
       // ...
   case condition2:
       // ...
   }

5. Range loop:
   for index, value := range slice {
       // ...
   }

Common Mistakes:
1. Using parentheses in if: if (x > 0) - Remove them!
2. Adding break in switch: Not needed (default behavior)
3. Ignoring errors: _, err := func() - Always check!
4. Using panic for normal errors: Return error instead
5. Forgetting defer executes at function end, not block end

Next Steps:
- Complete all exercises
- Check solutions
- Try the bonus challenge
- Move to Module 3: Structs & Interfaces
*/
