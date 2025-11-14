package calculator

import (
	"fmt"
	"testing"
)

// Basic test
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	expected := 5

	if result != expected {
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}
}

// Table-driven test (idiomatic Go)
func TestAddTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		a, b     int
		expected int
	}{
		{"positive numbers", 2, 3, 5},
		{"negative numbers", -2, -3, -5},
		{"mixed signs", -2, 3, 1},
		{"with zero", 0, 5, 5},
		{"both zero", 0, 0, 0},
		{"large numbers", 1000, 2000, 3000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Add(tt.a, tt.b)
			if got != tt.expected {
				t.Errorf("Add(%d, %d) = %d; want %d",
					tt.a, tt.b, got, tt.expected)
			}
		})
	}
}

// Test with error handling
func TestDivide(t *testing.T) {
	tests := []struct {
		name        string
		a, b        int
		expected    int
		expectError bool
	}{
		{"normal division", 10, 2, 5, false},
		{"division by zero", 10, 0, 0, true},
		{"negative numbers", -10, 2, -5, false},
		{"result is zero", 0, 5, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Divide(tt.a, tt.b)

			if tt.expectError {
				if err == nil {
					t.Errorf("Divide(%d, %d) expected error, got nil", tt.a, tt.b)
				}
			} else {
				if err != nil {
					t.Errorf("Divide(%d, %d) unexpected error: %v", tt.a, tt.b, err)
				}
				if got != tt.expected {
					t.Errorf("Divide(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.expected)
				}
			}
		})
	}
}

// Test for boolean function
func TestIsEven(t *testing.T) {
	tests := []struct {
		input    int
		expected bool
	}{
		{2, true},
		{3, false},
		{0, true},
		{-2, true},
		{-3, false},
		{100, true},
		{101, false},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("IsEven(%d)", tt.input), func(t *testing.T) {
			got := IsEven(tt.input)
			if got != tt.expected {
				t.Errorf("IsEven(%d) = %t; want %t", tt.input, got, tt.expected)
			}
		})
	}
}

// Benchmark tests (run with: go test -bench=.)
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(2, 3)
	}
}

func BenchmarkMultiply(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Multiply(123, 456)
	}
}

// Example test (shows up in documentation)
func ExampleAdd() {
	result := Add(2, 3)
	fmt.Println(result)
	// Output: 5
}

func ExampleDivide() {
	result, _ := Divide(10, 2)
	fmt.Println(result)
	// Output: 5
}

// Example with error
func ExampleDivide_error() {
	_, err := Divide(10, 0)
	fmt.Println(err)
	// Output: division by zero
}

// Test helper function
func assertEqual(t *testing.T, got, want int) {
	t.Helper() // Marks this as helper function
	if got != want {
		t.Errorf("got %d; want %d", got, want)
	}
}

// Using test helper
func TestSubtractWithHelper(t *testing.T) {
	assertEqual(t, Subtract(5, 3), 2)
	assertEqual(t, Subtract(10, 7), 3)
	assertEqual(t, Subtract(0, 5), -5)
}

/*
RUN TESTS:

go test                    # Run all tests
go test -v                 # Verbose output
go test -run TestAdd       # Run specific test
go test -cover             # Show coverage
go test -bench=.           # Run benchmarks
go test -race              # Check race conditions

EXPECTED OUTPUT:

PASS
ok      calculator    0.002s
*/
