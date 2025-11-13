# Module 3: Structs & Interfaces - Go's OOP

Learn how Go approaches object-oriented programming without classes!

## Topics Covered

1. Structs (Go's "classes")
2. Methods (value vs pointer receivers)
3. Interfaces (implicit implementation)
4. Composition over Inheritance
5. Embedding
6. Type Assertions and Type Switches

## Paradigm Shift for Java Developers

| Java Concept | Go Equivalent | Key Difference |
|--------------|---------------|----------------|
| Class | Struct | No methods inside struct |
| new MyClass() | MyStruct{} or &MyStruct{} | Explicit pointer choice |
| Inheritance | Embedding | No "extends" keyword |
| implements Interface | Implicit | No "implements" keyword! |
| Abstract class | Interface | Interfaces define behavior only |
| this | Receiver | Named receiver (not implicit) |
| Public/Private | Capital/lowercase | By naming convention |

## 1. Structs (Like Java Classes)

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

## 2. Methods

Methods are functions with receivers (like "this" in Java).

### Value Receiver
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

### Pointer Receiver
```go
// Pointer receiver - can modify original
func (p *Person) HaveBirthday() {
    p.Age++ // Modifies the original
}

// Go automatically dereferences
p := Person{Name: "Alice", Age: 25}
p.HaveBirthday()  // Go calls (&p).HaveBirthday()
```

**Rule of Thumb:**
- Use pointer receivers when you need to modify the struct
- Use pointer receivers for large structs (efficiency)
- Be consistent - don't mix value and pointer receivers

## 3. Interfaces (Implicit Implementation)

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

**Key Point:** If a type has all the methods of an interface, it implements the interface automatically!

### Empty Interface
```go
// interface{} accepts ANY type (like Object in Java)
var anything interface{}
anything = 42
anything = "hello"
anything = []int{1, 2, 3}

// Go 1.18+: use 'any' (alias for interface{})
var value any = "hello"
```

## 4. Composition Over Inheritance

Go doesn't have inheritance. Use composition instead!

### Java Inheritance
```java
public class Animal {
    public void eat() { }
}

public class Dog extends Animal {
    public void bark() { }
}
```

### Go Composition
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

## 5. Embedding (Promotion)

Embedding allows field/method promotion (similar to inheritance).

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

**Embedding Rules:**
- Embedded fields are promoted to the outer struct
- Can override promoted methods
- Not true inheritance - just convenience

## 6. Interface Composition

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

## 7. Type Assertions and Type Switches

### Type Assertion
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

### Type Switch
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

## Common Patterns

### Interface for Testing (Like Java's Dependency Injection)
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

### Stringer Interface (Like toString() in Java)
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

## Key Takeaways for Java Developers

1. **No Classes:** Structs + methods
2. **No Inheritance:** Composition and embedding
3. **Implicit Interfaces:** No "implements" keyword
4. **Small Interfaces:** Prefer single-method interfaces
5. **Value vs Pointer:** Choose receiver type carefully
6. **Exported Names:** Capital = public, lowercase = private
7. **No Constructors:** Use NewXxx() convention

## Best Practices

1. Accept interfaces, return structs
2. Keep interfaces small (1-3 methods ideal)
3. Define interfaces where they're used, not where they're implemented
4. Use pointer receivers for methods that modify or for large structs
5. Don't start with interfaces - add them when needed

## Anti-Patterns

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

Happy coding! This might feel strange coming from Java, but it's powerful and simple.
