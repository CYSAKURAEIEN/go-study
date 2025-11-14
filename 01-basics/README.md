# 模块 1：Go 基础 - 面向 Java 开发者

欢迎来到第一个模块！本模块将涵盖 Go 的基础构建块。

## 涵盖主题

1. 变量和常量
2. 基本类型
3. 函数
4. 指针
5. 数组和切片
6. 映射（Map）

## 本模块的文件

- `main.go` - 演示所有概念的主要示例
- `exercises.go` - 供您完成的练习
- `solutions/exercises_solution.go` - 练习的解决方案

## 1. 变量和常量

### Java
```java
// Java
int age = 25;
final String name = "John";
String city;  // 默认为 null
```

### Go
```go
// Go - 多种声明变量的方式
var age int = 25
var name string = "John"
city := "New York"  // 短声明（类型推断）

// 常量
const Pi = 3.14159
const MaxUsers = 100
```

**关键区别：**
- Go 有 `:=` 短声明（仅在函数内部）
- Go 中没有 `null` - 变量有"零值"（0、""、false、nil）
- 常量在编译时求值
- 未使用的变量在 Go 中是编译错误！

## 2. 基本类型

### 对比表

| Java 类型 | Go 类型 | 零值 |
|-----------|---------|------------|
| `int` | `int`（平台相关） | 0 |
| `long` | `int64` | 0 |
| `float` | `float32` | 0.0 |
| `double` | `float64` | 0.0 |
| `boolean` | `bool` | false |
| `String` | `string` | "" |
| `byte` | `byte`（uint8 的别名） | 0 |

**Go 特有类型：**
- `int8`、`int16`、`int32`、`int64`
- `uint8`、`uint16`、`uint32`、`uint64`
- `rune`（int32 的别名，表示 Unicode 代码点）

## 3. 函数

### Java
```java
public int add(int a, int b) {
    return a + b;
}
```

### Go
```go
// 基本函数
func add(a int, b int) int {
    return a + b
}

// 相同类型参数 - 更短的语法
func multiply(a, b int) int {
    return a * b
}

// 多返回值 - 这很强大！
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}

// 命名返回值
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return  // 裸返回
}
```

**关键特性：**
- 多返回值（通常是值 + 错误）
- 命名返回值
- 没有函数重载
- 没有默认参数

## 4. 指针

### Java
```java
// Java - 所有对象都是引用（除了基本类型）
Person p = new Person();  // p 是一个引用
```

### Go
```go
// Go - 显式指针（但比 C/C++ 简单）
x := 10
p := &x      // p 是指向 x 的指针
fmt.Println(*p)  // 解引用以获取值：10
*p = 20      // 通过指针更改值

// 没有指针运算（比 C 更安全）
// 无需担心释放内存（GC 处理）
```

**要点：**
- `&` 获取地址（指针）
- `*` 解引用（获取值）
- 没有指针运算
- 用于效率和修改

## 5. 数组和切片

### 数组（固定大小）
```go
// 固定大小，很少直接使用
var arr [5]int  // [0 0 0 0 0]
arr[0] = 1
```

### 切片（动态，类似 ArrayList）
```go
// 切片类似 Java 的 ArrayList
numbers := []int{1, 2, 3, 4, 5}
numbers = append(numbers, 6)  // 添加元素

// 创建带容量的切片
slice := make([]int, 5)      // 长度 5
slice2 := make([]int, 0, 10) // 长度 0，容量 10

// 切片操作
subset := numbers[1:4]  // [2, 3, 4]
```

**Java vs Go：**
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

## 6. 映射（Map）

### Java
```java
HashMap<String, Integer> ages = new HashMap<>();
ages.put("John", 25);
Integer age = ages.get("John");
```

### Go
```go
// 创建映射
ages := make(map[string]int)
ages["John"] = 25

// 映射字面量
ages := map[string]int{
    "John": 25,
    "Jane": 30,
}

// 检查键是否存在
age, exists := ages["John"]
if exists {
    fmt.Println(age)
}

// 删除
delete(ages, "John")
```

## 运行示例

```bash
cd 01-basics
go run main.go
```

## 练习

打开 `exercises.go` 并完成 TODO。运行方式：
```bash
go run exercises.go
```

对照 `solutions/exercises_solution.go` 检查你的答案

## Java 开发者的常见陷阱

1. **未使用的变量/导入是错误** - Go 强制代码整洁
2. **没有隐式类型转换** - 必须显式转换
3. **`:=` 只在函数中有效** - 包级别使用 `var`
4. **切片 vs 数组** - 几乎总是使用切片
5. **映射访问返回零值** - 在重要时始终检查键是否存在

## 下一步

完成本模块后：
1. 完成所有练习
2. 实验代码
3. 进入模块 2：控制结构与错误处理

## 快速参考

```go
// 变量声明
var name string = "value"
name := "value"  // 短形式

// 函数
func functionName(param type) returnType {
    return value
}

// 指针
ptr := &variable
value := *ptr

// 切片
slice := []int{1, 2, 3}
slice = append(slice, 4)

// 映射
m := make(map[string]int)
m["key"] = value
```

编码愉快！
