# 模块 2：控制结构与错误处理

本模块涵盖 Go 的控制流及其独特的错误处理方法——这里没有 try-catch！

## 涵盖的主题

1. If/Else 语句
2. Switch 语句
3. 循环（for 就是你所需的一切！）
4. Defer、Panic 和 Recover
5. 错误处理模式

## 与 Java 的关键区别

| 特性 | Java | Go |
|---------|------|-----|
| 条件语句 | `if (condition)` | `if condition`（无需括号！） |
| While 循环 | `while`、`do-while` | 只有 `for`（用作 while） |
| Foreach | `for (T item : list)` | `for _, item := range list` |
| 异常 | `try-catch-finally` | 返回错误值 |
| 三元运算符 | `condition ? a : b` | 无三元运算符 |

## 1. If/Else 语句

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

**关键特性：** 带初始化的 if 语句将变量的作用域限定在 if 块内。

## 2. Switch 语句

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

**关键区别：**
- 默认不会自动穿透（如需要可使用 `fallthrough` 关键字）
- 可以对任何可比较类型进行 switch
- 无条件的 switch 就像 if-else 链

## 3. 循环

Go 只有 `for` 循环，但它们功能强大！

### 传统 For 循环
```go
// Like Java's for loop
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

### While 风格循环
```go
// No "while" keyword - use for instead
count := 0
for count < 5 {
    fmt.Println(count)
    count++
}
```

### 无限循环
```go
for {
    // Forever loop (like while(true))
    // Use break to exit
}
```

### Range 循环（类似增强 For）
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

### 循环控制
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

## 4. Defer、Panic 和 Recover

### Defer（类似 Finally，但更好）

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

### Panic（类似抛出异常）

```go
// Use panic for unrecoverable errors
func divide(a, b int) int {
    if b == 0 {
        panic("division by zero")  // Don't do this - return error instead!
    }
    return a / b
}
```

**重要：** Panic 应该很少使用！应使用错误返回。

### Recover（类似 Catch）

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

## 5. 错误处理（Go 的方式）

### Java 方法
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

### Go 方法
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

### 创建错误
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

### 错误处理模式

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

## 常见模式

### 早返回模式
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

### 守卫子句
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

## 运行示例

```bash
cd 02-control-structures
go run main.go
```

## 练习

完成 `exercises.go` 中的练习以实践：
- 编写清晰的条件语句
- 有效使用 switch
- 使用不同的循环样式
- 正确的错误处理

## Java 开发者的关键要点

1. **If 语句无需括号：** `if x > 0 {` 而不是 `if (x > 0) {`
2. **Switch 不会穿透：** 无需 `break`
3. **只有 For 循环：** 但它们可以替代 while、do-while 和 foreach
4. **Defer 功能强大：** 用于清理，不仅仅是关闭文件
5. **错误是值：** 没有异常，显式返回错误
6. **检查每个错误：** `if err != nil` 模式是惯用的
7. **没有 Try-Catch：** 使用错误返回和 defer 进行清理

## 要避免的反模式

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

祝编码愉快！
