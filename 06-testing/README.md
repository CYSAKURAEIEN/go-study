# Module 6: Testing in Go

Learn Go's built-in testing framework - simple yet powerful!

## Why Go Testing is Great

| Java (JUnit) | Go (testing package) |
|--------------|----------------------|
| @Test annotation | func TestXxx(t *testing.T) |
| assertEquals(...) | if got != want { t.Errorf(...) } |
| @Before, @After | Setup in test function |
| maven test | go test |

## Topics

1. Writing Tests
2. Table-Driven Tests
3. Test Coverage
4. Benchmarks
5. Example Tests
6. Test Helpers

## 1. Basic Test

```go
// calculator.go
package calculator

func Add(a, b int) int {
    return a + b
}

// calculator_test.go
package calculator

import "testing"

func TestAdd(t *testing.T) {
    result := Add(2, 3)
    if result != 5 {
        t.Errorf("Add(2, 3) = %d; want 5", result)
    }
}
```

Run: `go test`

## 2. Table-Driven Tests (Idiomatic Go)

```go
func TestAdd(t *testing.T) {
    tests := []struct {
        name string
        a, b int
        want int
    }{
        {"positive numbers", 2, 3, 5},
        {"negative numbers", -2, -3, -5},
        {"mixed", -2, 3, 1},
        {"zeros", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := Add(tt.a, tt.b)
            if got != tt.want {
                t.Errorf("Add(%d, %d) = %d; want %d",
                    tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

## 3. Test Coverage

```bash
go test -cover                  # Show coverage percentage
go test -coverprofile=cover.out # Generate coverage file
go tool cover -html=cover.out   # View in browser
```

## 4. Benchmarks

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

Run: `go test -bench=.`

## 5. Example Tests (Documentation)

```go
func ExampleAdd() {
    result := Add(2, 3)
    fmt.Println(result)
    // Output: 5
}
```

## Testing Commands

```bash
go test                    # Run tests
go test -v                 # Verbose output
go test -run TestAdd       # Run specific test
go test ./...              # Test all packages
go test -cover             # Show coverage
go test -bench=.           # Run benchmarks
go test -race              # Check for race conditions
```

## Best Practices

1. **File naming:** `xxx_test.go`
2. **Function naming:** `TestXxx(t *testing.T)`
3. **Use table-driven tests** - idiomatic Go
4. **Test public API** - not implementation details
5. **Use t.Helper()** for test helpers
6. **Parallel tests:** `t.Parallel()` for independent tests

## Common Patterns

### Setup and Teardown
```go
func TestMain(m *testing.M) {
    // Setup
    setup()

    // Run tests
    code := m.Run()

    // Teardown
    teardown()

    os.Exit(code)
}
```

### Test Helpers
```go
func assertEqual(t *testing.T, got, want int) {
    t.Helper()  // Marks as helper
    if got != want {
        t.Errorf("got %d; want %d", got, want)
    }
}
```

Simple and effective!
