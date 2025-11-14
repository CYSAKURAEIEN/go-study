# Module 1: Go Basics for Java Developers

Welcome to your first module! This will cover the fundamental building blocks of Go.

## Topics Covered

1. Variables and Constants
2. Basic Types
3. Functions
4. Pointers
5. Arrays and Slices
6. Maps

## Files in This Module

- `main.go` - Main examples demonstrating all concepts
- `exercises.go` - Practice exercises for you to complete
- `solutions/exercises_solution.go` - Solutions to exercises

## 1. Variables and Constants

### Java
```java
// Java
int age = 25;
final String name = "John";
String city;  // null by default
```

### Go
```go
// Go - Multiple ways to declare variables
var age int = 25
var name string = "John"
city := "New York"  // Short declaration (type inferred)

// Constants
const Pi = 3.14159
const MaxUsers = 100
```

**Key Differences:**
- Go has `:=` short declaration (only inside functions)
- No `null` in Go - variables have "zero values" (0, "", false, nil)
- Constants are evaluated at compile time
- Unused variables are compile errors in Go!

## 2. Basic Types

### Comparison Table

| Java Type | Go Type | Zero Value |
|-----------|---------|------------|
| `int` | `int` (platform dependent) | 0 |
| `long` | `int64` | 0 |
| `float` | `float32` | 0.0 |
| `double` | `float64` | 0.0 |
| `boolean` | `bool` | false |
| `String` | `string` | "" |
| `byte` | `byte` (alias for uint8) | 0 |

**Go-specific types:**
- `int8`, `int16`, `int32`, `int64`
- `uint8`, `uint16`, `uint32`, `uint64`
- `rune` (alias for int32, represents a Unicode code point)

## 3. Functions

### Java
```java
public int add(int a, int b) {
    return a + b;
}
```

### Go
```go
// Basic function
func add(a int, b int) int {
    return a + b
}

// Same type parameters - shorter syntax
func multiply(a, b int) int {
    return a * b
}

// MULTIPLE RETURN VALUES - This is huge!
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}

// Named return values
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // naked return
}
```

**Key Features:**
- Multiple return values (commonly value + error)
- Named return values
- No function overloading
- No default parameters

## 4. Pointers

### Java
```java
// Java - Everything is a reference (except primitives)
Person p = new Person();  // p is a reference
```

### Go
```go
// Go - Explicit pointers (but simpler than C/C++)
x := 10
p := &x      // p is a pointer to x
fmt.Println(*p)  // Dereference to get value: 10
*p = 20      // Change value through pointer

// No pointer arithmetic (safer than C)
// No need to worry about freeing memory (GC handles it)
```

**Key Points:**
- `&` gets the address (pointer)
- `*` dereferences (gets value)
- No pointer arithmetic
- Used for efficiency and mutation

## 5. Arrays and Slices

### Arrays (Fixed Size)
```go
// Fixed size, rarely used directly
var arr [5]int  // [0 0 0 0 0]
arr[0] = 1
```

### Slices (Dynamic, Like ArrayList)
```go
// Slices are like Java's ArrayList
numbers := []int{1, 2, 3, 4, 5}
numbers = append(numbers, 6)  // Add element

// Make slice with capacity
slice := make([]int, 5)      // length 5
slice2 := make([]int, 0, 10) // length 0, capacity 10

// Slicing
subset := numbers[1:4]  // [2, 3, 4]
```

**Java vs Go:**
```java
// Java
ArrayList<Integer> list = new ArrayList<>();
list.add(1);
int first = list.get(0);
```

```go
// Go
slice := []int{}
slice = append(slice, 1)
first := slice[0]
```

## 6. Maps

### Java
```java
HashMap<String, Integer> ages = new HashMap<>();
ages.put("John", 25);
Integer age = ages.get("John");
```

### Go
```go
// Make a map
ages := make(map[string]int)
ages["John"] = 25

// Map literal
ages := map[string]int{
    "John": 25,
    "Jane": 30,
}

// Check if key exists
age, exists := ages["John"]
if exists {
    fmt.Println(age)
}

// Delete
delete(ages, "John")
```

## Running the Examples

```bash
cd 01-basics
go run main.go
```

## Exercises

Open `exercises.go` and complete the TODOs. Run with:
```bash
go run exercises.go
```

Check your work against `solutions/exercises_solution.go`

## Common Pitfalls for Java Developers

1. **Unused variables/imports are errors** - Go enforces clean code
2. **No implicit type conversion** - Must explicitly convert
3. **`:=` only works in functions** - Use `var` at package level
4. **Slice vs Array** - Almost always use slices
5. **Map access returns zero value** - Always check if key exists when it matters

## Next Steps

After completing this module:
1. Complete all exercises
2. Experiment with the code
3. Move to Module 2: Control Structures & Error Handling

## Quick Reference

```go
// Variable declaration
var name string = "value"
name := "value"  // short form

// Function
func functionName(param type) returnType {
    return value
}

// Pointer
ptr := &variable
value := *ptr

// Slice
slice := []int{1, 2, 3}
slice = append(slice, 4)

// Map
m := make(map[string]int)
m["key"] = value
```

Happy coding!
