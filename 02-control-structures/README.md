# Module 2: Control Structures & Error Handling

This module covers Go's control flow and its unique approach to error handling - no try-catch here!

## Topics Covered

1. If/Else Statements
2. Switch Statements
3. Loops (for is all you need!)
4. Defer, Panic, and Recover
5. Error Handling Patterns

## Key Differences from Java

| Feature | Java | Go |
|---------|------|-----|
| Conditional | `if (condition)` | `if condition` (no parentheses!) |
| While loop | `while`, `do-while` | Only `for` (used as while) |
| Foreach | `for (T item : list)` | `for _, item := range list` |
| Exception | `try-catch-finally` | Return error values |
| Ternary | `condition ? a : b` | No ternary operator |

## 1. If/Else Statements

### Java
```java
if (age >= 18) {
    System.out.println("Adult");
} else if (age >= 13) {
    System.out.println("Teenager");
} else {
    System.out.println("Child");
}
```

### Go
```go
// No parentheses needed!
if age >= 18 {
    fmt.Println("Adult")
} else if age >= 13 {
    fmt.Println("Teenager")
} else {
    fmt.Println("Child")
}

// If with initialization statement (very common!)
if err := doSomething(); err != nil {
    fmt.Println("Error:", err)
}
// err is scoped to the if block
```

**Key Feature:** If with initialization keeps variables scoped to the if block.

## 2. Switch Statements

### Java
```java
switch (day) {
    case "Monday":
    case "Tuesday":
        System.out.println("Weekday");
        break;  // Need explicit break!
    case "Saturday":
    case "Sunday":
        System.out.println("Weekend");
        break;
    default:
        System.out.println("Invalid");
}
```

### Go
```go
// No break needed - doesn't fall through by default!
switch day {
case "Monday", "Tuesday":  // Multiple values in one case
    fmt.Println("Weekday")
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Invalid")
}

// Switch without condition (replaces if-else chains)
switch {
case age < 13:
    fmt.Println("Child")
case age < 18:
    fmt.Println("Teenager")
default:
    fmt.Println("Adult")
}

// Switch with initialization
switch num := getValue(); {
case num < 0:
    fmt.Println("Negative")
case num == 0:
    fmt.Println("Zero")
default:
    fmt.Println("Positive")
}
```

**Key Differences:**
- No automatic fall-through (use `fallthrough` keyword if needed)
- Can switch on any comparable type
- Switch without condition is like if-else chain

## 3. Loops

Go has only `for` loops, but they're versatile!

### Traditional For Loop
```go
// Like Java's for loop
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

### While-Style Loop
```go
// No "while" keyword - use for instead
count := 0
for count < 5 {
    fmt.Println(count)
    count++
}
```

### Infinite Loop
```go
for {
    // Forever loop (like while(true))
    // Use break to exit
}
```

### Range Loop (Like Enhanced For)
```go
// Iterate over slice
fruits := []string{"apple", "banana", "cherry"}
for index, value := range fruits {
    fmt.Printf("%d: %s\n", index, value)
}

// Ignore index
for _, fruit := range fruits {
    fmt.Println(fruit)
}

// Only index
for i := range fruits {
    fmt.Println(i)
}

// Iterate over map
ages := map[string]int{"Alice": 25, "Bob": 30}
for name, age := range ages {
    fmt.Printf("%s is %d\n", name, age)
}
```

### Loop Control
```go
// break - exit loop
for i := 0; i < 10; i++ {
    if i == 5 {
        break
    }
}

// continue - skip to next iteration
for i := 0; i < 10; i++ {
    if i%2 == 0 {
        continue
    }
    fmt.Println(i) // Only odd numbers
}

// Labels for nested loops
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if i*j > 4 {
            break outer  // Break outer loop
        }
    }
}
```

## 4. Defer, Panic, and Recover

### Defer (Like Finally, but Better)

```go
// Defer executes after function returns
func readFile(filename string) {
    file, err := os.Open(filename)
    if err != nil {
        return
    }
    defer file.Close()  // Will execute when function returns

    // Work with file
    // No need for try-finally!
}

// Multiple defers execute in LIFO order
func example() {
    defer fmt.Println("Third")
    defer fmt.Println("Second")
    defer fmt.Println("First")
    // Prints: First, Second, Third
}
```

### Panic (Like Throwing Exception)

```go
// Use panic for unrecoverable errors
func divide(a, b int) int {
    if b == 0 {
        panic("division by zero")  // Don't do this - return error instead!
    }
    return a / b
}
```

**Important:** Panic should be rare! Use error returns instead.

### Recover (Like Catch)

```go
func safeFunction() {
    defer func() {
        if r := recover(); r != nil {
            fmt.Println("Recovered from:", r)
        }
    }()

    // Code that might panic
    panic("something went wrong")
}
```

## 5. Error Handling (The Go Way)

### Java Approach
```java
try {
    File file = new File("data.txt");
    // Use file
} catch (IOException e) {
    System.err.println("Error: " + e.getMessage());
} finally {
    // Cleanup
}
```

### Go Approach
```go
// Errors are values - return them!
file, err := os.Open("data.txt")
if err != nil {
    fmt.Println("Error:", err)
    return err
}
defer file.Close()

// Use file
```

### Creating Errors
```go
import "errors"

// Simple error
err := errors.New("something went wrong")

// Formatted error
err := fmt.Errorf("invalid value: %d", value)

// Custom error type
type ValidationError struct {
    Field string
    Value string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for %s: %s", e.Field, e.Value)
}
```

### Error Handling Patterns

```go
// 1. Check and return
func doSomething() error {
    err := operation()
    if err != nil {
        return err  // Propagate error
    }
    return nil
}

// 2. Check and wrap (add context)
func processFile(name string) error {
    err := readFile(name)
    if err != nil {
        return fmt.Errorf("processing %s: %w", name, err)
    }
    return nil
}

// 3. Check and handle
func getData() ([]byte, error) {
    data, err := fetchData()
    if err != nil {
        log.Println("Fetch failed:", err)
        return defaultData(), nil  // Return default
    }
    return data, nil
}

// 4. Multiple errors
func validateUser(user User) error {
    if user.Name == "" {
        return errors.New("name is required")
    }
    if user.Age < 0 {
        return errors.New("age must be positive")
    }
    return nil
}
```

## Common Patterns

### Early Return Pattern
```go
func processRequest(req Request) error {
    // Validate inputs
    if req.ID == 0 {
        return errors.New("ID required")
    }

    // Process
    data, err := fetchData(req.ID)
    if err != nil {
        return err
    }

    // Transform
    result := transform(data)

    return save(result)
}
```

### Guard Clauses
```go
func divide(a, b float64) (float64, error) {
    // Guard clause
    if b == 0 {
        return 0, errors.New("division by zero")
    }

    // Happy path
    return a / b, nil
}
```

## Running Examples

```bash
cd 02-control-structures
go run main.go
```

## Exercises

Complete the exercises in `exercises.go` to practice:
- Writing clean conditionals
- Using switch effectively
- Working with different loop styles
- Proper error handling

## Key Takeaways for Java Developers

1. **No Parentheses in If:** `if x > 0 {` not `if (x > 0) {`
2. **Switch Doesn't Fall Through:** No need for `break`
3. **Only For Loops:** But they replace while, do-while, and foreach
4. **Defer is Powerful:** Use it for cleanup, not just closing files
5. **Errors Are Values:** No exceptions, return errors explicitly
6. **Check Every Error:** The `if err != nil` pattern is idiomatic
7. **No Try-Catch:** Use error returns and defer for cleanup

## Anti-Patterns to Avoid

```go
// DON'T: Ignore errors
data, _ := readFile()  // Bad! Check the error

// DON'T: Panic for normal errors
if err != nil {
    panic(err)  // Bad! Return the error
}

// DON'T: Use panic for control flow
func checkAge(age int) {
    if age < 18 {
        panic("too young")  // Bad! Return an error
    }
}

// DO: Return errors
func checkAge(age int) error {
    if age < 18 {
        return errors.New("age must be 18 or older")
    }
    return nil
}
```

Happy coding!
