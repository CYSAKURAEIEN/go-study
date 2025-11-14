# 模块 3：Structs 与 Interfaces - Go 的 OOP

学习 Go 如何在没有类的情况下实现面向对象编程！

## 涵盖的主题

1. Structs（Go 的"类"）
2. 方法（值接收者 vs 指针接收者）
3. Interfaces（隐式实现）
4. 组合优于继承
5. 嵌入
6. 类型断言和类型 Switch

## Java 开发者的范式转变

| Java 概念 | Go 等价物 | 关键区别 |
|--------------|---------------|----------------|
| Class | Struct | 方法不在 struct 内部 |
| new MyClass() | MyStruct{} 或 &MyStruct{} | 显式指针选择 |
| Inheritance | Embedding | 没有 "extends" 关键字 |
| implements Interface | Implicit | 没有 "implements" 关键字！ |
| Abstract class | Interface | Interfaces 只定义行为 |
| this | Receiver | 命名接收者（非隐式） |
| Public/Private | Capital/lowercase | 通过命名约定 |

## 1. Structs（类似 Java 类）

### Java
```java
public class Person {
    private String name;
    private int age;

    public Person(String name, int age) {
        this.name = name;
        this.age = age;
    }

    public String getName() { return name; }
    public void setName(String name) { this.name = name; }
}
```

### Go
```go
// Struct definition (like class without methods)
type Person struct {
    Name string // Capital = exported (public)
    Age  int
    city string // lowercase = unexported (private)
}

// Constructor pattern (convention, not enforced)
func NewPerson(name string, age int) *Person {
    return &Person{
        Name: name,
        Age:  age,
    }
}

// Create instances
p1 := Person{Name: "Alice", Age: 25}
p2 := &Person{Name: "Bob", Age: 30}  // pointer
p3 := new(Person)  // zero values
```

## 2. 方法

方法是带接收者的函数（类似 Java 中的 "this"）。

### 值接收者
```go
// Value receiver - receives a copy
func (p Person) Greet() string {
    return fmt.Sprintf("Hi, I'm %s", p.Name)
}

// Cannot modify original
func (p Person) HaveBirthday() {
    p.Age++ // Only modifies the copy!
}
```

### 指针接收者
```go
// Pointer receiver - can modify original
func (p *Person) HaveBirthday() {
    p.Age++ // Modifies the original
}

// Go automatically dereferences
p := Person{Name: "Alice", Age: 25}
p.HaveBirthday()  // Go calls (&p).HaveBirthday()
```

**经验法则：**
- 当需要修改 struct 时使用指针接收者
- 对于大型 struct 使用指针接收者（效率）
- 保持一致性 - 不要混用值和指针接收者

## 3. Interfaces（隐式实现）

### Java
```java
public interface Speaker {
    String speak();
}

public class Dog implements Speaker {  // explicit
    public String speak() {
        return "Woof!";
    }
}
```

### Go
```go
// Define interface
type Speaker interface {
    Speak() string
}

// Implement by having the method - NO "implements" keyword!
type Dog struct {
    Name string
}

func (d Dog) Speak() string {
    return "Woof!"
}

// Dog automatically satisfies Speaker interface
var s Speaker = Dog{Name: "Buddy"}
fmt.Println(s.Speak())
```

**关键点：** 如果一个类型拥有接口的所有方法，它就自动实现了该接口！

### 空接口
```go
// interface{} accepts ANY type (like Object in Java)
var anything interface{}
anything = 42
anything = "hello"
anything = []int{1, 2, 3}

// Go 1.18+: use 'any' (alias for interface{})
var value any = "hello"
```

## 4. 组合优于继承

Go 没有继承。改用组合！

### Java 继承
```java
public class Animal {
    public void eat() { }
}

public class Dog extends Animal {
    public void bark() { }
}
```

### Go 组合
```go
// Base "class"
type Animal struct {
    Name string
}

func (a Animal) Eat() {
    fmt.Println(a.Name, "is eating")
}

// Composition - has an Animal
type Dog struct {
    Animal Animal // explicit field
    Breed  string
}

func (d Dog) Bark() {
    fmt.Println(d.Animal.Name, "says woof!")
}

// Usage
dog := Dog{
    Animal: Animal{Name: "Buddy"},
    Breed:  "Golden Retriever",
}
dog.Animal.Eat()
dog.Bark()
```

## 5. Embedding（提升）

嵌入允许字段/方法提升（类似继承）。

```go
// Embedded struct (anonymous field)
type Dog struct {
    Animal  // embedded - no field name!
    Breed string
}

func (d Dog) Bark() {
    fmt.Println(d.Name, "says woof!") // Name promoted from Animal!
}

// Usage
dog := Dog{
    Animal: Animal{Name: "Buddy"},
    Breed:  "Golden Retriever",
}
dog.Eat()  // Animal's method promoted to Dog!
dog.Bark()
```

**嵌入规则：**
- 嵌入字段被提升到外部 struct
- 可以重写提升的方法
- 不是真正的继承 - 只是便利性

## 6. Interface 组合

```go
// Small interfaces are idiomatic
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// Compose interfaces
type ReadWriter interface {
    Reader
    Writer
}

// Any type with Read() and Write() implements ReadWriter
```

## 7. 类型断言和类型 Switch

### 类型断言
```go
var i interface{} = "hello"

// Type assertion
s := i.(string)  // Gets string, panics if wrong type
fmt.Println(s)

// Safe type assertion
s, ok := i.(string)
if ok {
    fmt.Println(s)
} else {
    fmt.Println("not a string")
}
```

### 类型 Switch
```go
func describe(i interface{}) {
    switch v := i.(type) {
    case int:
        fmt.Printf("Integer: %d\n", v)
    case string:
        fmt.Printf("String: %s\n", v)
    case bool:
        fmt.Printf("Boolean: %t\n", v)
    default:
        fmt.Printf("Unknown type: %T\n", v)
    }
}
```

## 常见模式

### 用于测试的接口（类似 Java 的依赖注入）
```go
// Interface for database
type UserStore interface {
    GetUser(id int) (*User, error)
    SaveUser(user *User) error
}

// Real implementation
type PostgresStore struct { /* ... */ }
func (p *PostgresStore) GetUser(id int) (*User, error) { /* ... */ }
func (p *PostgresStore) SaveUser(user *User) error { /* ... */ }

// Mock for testing
type MockStore struct { /* ... */ }
func (m *MockStore) GetUser(id int) (*User, error) { /* ... */ }
func (m *MockStore) SaveUser(user *User) error { /* ... */ }

// Service depends on interface, not implementation
type UserService struct {
    store UserStore  // Can be PostgresStore or MockStore!
}
```

### Stringer Interface（类似 Java 中的 toString()）
```go
type Stringer interface {
    String() string
}

type Person struct {
    Name string
    Age  int
}

func (p Person) String() string {
    return fmt.Sprintf("%s (%d years old)", p.Name, p.Age)
}

p := Person{Name: "Alice", Age: 25}
fmt.Println(p)  // Automatically calls String()
```

## Java 开发者的关键要点

1. **没有类：** Structs + 方法
2. **没有继承：** 组合和嵌入
3. **隐式接口：** 没有 "implements" 关键字
4. **小型接口：** 优先使用单方法接口
5. **值 vs 指针：** 仔细选择接收者类型
6. **导出名称：** Capital = 公共，lowercase = 私有
7. **没有构造函数：** 使用 NewXxx() 约定

## 最佳实践

1. 接受接口，返回 struct
2. 保持接口小型（1-3 个方法理想）
3. 在使用接口的地方定义接口，而不是在实现的地方
4. 对修改的方法或大型 struct 使用指针接收者
5. 不要从接口开始 - 在需要时添加它们

## 反模式

```go
// DON'T: Java-style getter/setter
type Person struct {
    name string
}
func (p *Person) GetName() string { return p.name }
func (p *Person) SetName(n string) { p.name = n }

// DO: Export field directly
type Person struct {
    Name string  // Direct access
}

// DON'T: Large interfaces
type SuperInterface interface {
    Method1()
    Method2()
    Method3()
    // ... 20 more methods
}

// DO: Small, focused interfaces
type Reader interface {
    Read(p []byte) (n int, err error)
}
```

祝编码愉快！从 Java 过来可能感觉很奇怪，但这很强大且简单。
