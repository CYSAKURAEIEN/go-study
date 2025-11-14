package main

import "fmt"

// TODO: Complete these exercises on structs and interfaces

func main() {
	fmt.Println("=== Module 3 Exercises ===\n")
	testExercise1()
	testExercise2()
	testExercise3()
	fmt.Println("\n=== Exercises completed! ===")
}

// EXERCISE 1: Create a BankAccount struct with methods
// TODO:
// 1. Create a BankAccount struct with: AccountNumber (string), Balance (float64), Owner (string)
// 2. Add method: Deposit(amount float64) error - increases balance, error if amount <= 0
// 3. Add method: Withdraw(amount float64) error - decreases balance, error if insufficient funds
// 4. Add method: String() string - returns formatted account info
// Use pointer receivers where appropriate!

type BankAccount struct {
	// TODO: Add fields
}

func (ba *BankAccount) Deposit(amount float64) error {
	// TODO: Implement
	return nil
}

func (ba *BankAccount) Withdraw(amount float64) error {
	// TODO: Implement
	return nil
}

func (ba *BankAccount) String() string {
	// TODO: Implement
	return ""
}

func testExercise1() {
	fmt.Println("--- Exercise 1: Bank Account ---")
	// TODO: Test your implementation
	fmt.Println("TODO: Complete Exercise 1\n")
}

// EXERCISE 2: Implement interfaces
// TODO: Create Employee and Contractor structs that both implement Worker interface

type Worker interface {
	Work() string
	GetPaid() float64
}

// TODO: Implement Employee and Contractor structs and their methods

func testExercise2() {
	fmt.Println("--- Exercise 2: Worker Interface ---")
	// TODO: Test your implementation
	fmt.Println("TODO: Complete Exercise 2\n")
}

// EXERCISE 3: Composition - Build a Library system
// TODO:
// 1. Create Book struct with: Title, Author, ISBN, Available (bool)
// 2. Create Library struct that contains slice of Book pointers
// 3. Add method to Library: AddBook(*Book)
// 4. Add method to Library: FindByAuthor(author string) []*Book
// 5. Add method to Library: CheckOut(isbn string) error

type Book struct {
	// TODO: Add fields
}

type Library struct {
	// TODO: Add fields
}

func testExercise3() {
	fmt.Println("--- Exercise 3: Library System ---")
	// TODO: Test your implementation
	fmt.Println("TODO: Complete Exercise 3\n")
}

/* Check solutions in: solutions/exercises_solution.go */
