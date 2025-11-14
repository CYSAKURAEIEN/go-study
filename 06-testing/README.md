# 模块 6：Go 中的测试

学习 Go 的内置测试框架 - 简单而强大！

## 为什么 Go 测试很棒

| Java（JUnit） | Go（testing 包） |
|--------------|----------------------|
| @Test 注解 | func TestXxx(t *testing.T) |
| assertEquals(...) | if got != want { t.Errorf(...) } |
| @Before、@After | 在测试函数中设置 |
| maven test | go test |

## 主题

1. 编写测试
2. 表驱动测试
3. 测试覆盖率
4. 基准测试
5. 示例测试
6. 测试辅助函数

## 1. 基本测试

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

运行：`go test`

## 2. 表驱动测试（惯用的 Go）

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

## 3. 测试覆盖率

```bash
go test -cover                  # Show coverage percentage
go test -coverprofile=cover.out # Generate coverage file
go tool cover -html=cover.out   # View in browser
```

## 4. 基准测试

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(2, 3)
    }
}
```

运行：`go test -bench=.`

## 5. 示例测试（文档）

```go
func ExampleAdd() {
    result := Add(2, 3)
    fmt.Println(result)
    // Output: 5
}
```

## 测试命令

```bash
go test                    # Run tests
go test -v                 # Verbose output
go test -run TestAdd       # Run specific test
go test ./...              # Test all packages
go test -cover             # Show coverage
go test -bench=.           # Run benchmarks
go test -race              # Check for race conditions
```

## 最佳实践

1. **文件命名：** `xxx_test.go`
2. **函数命名：** `TestXxx(t *testing.T)`
3. **使用表驱动测试** - 惯用的 Go
4. **测试公共 API** - 而非实现细节
5. **使用 t.Helper()** 用于测试辅助函数
6. **并行测试：** 对于独立测试使用 `t.Parallel()`

## 常见模式

### 设置和清理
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

### 测试辅助函数
```go
func assertEqual(t *testing.T, got, want int) {
    t.Helper()  // Marks as helper
    if got != want {
        t.Errorf("got %d; want %d", got, want)
    }
}
```

简单而有效！
