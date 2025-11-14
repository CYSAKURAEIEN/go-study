package main

import (
	"fmt"
	"math"
)

func main() {
	fmt.Println("=== Structs & Interfaces for Java Developers ===\n")

	// 1. Structs Basics
	demonstrateStructs()

	// 2. Methods (Value vs Pointer Receivers)
	demonstrateMethods()

	// 3. Interfaces
	demonstrateInterfaces()

	// 4. Composition vs Inheritance
	demonstrateComposition()

	// 5. Embedding
	demonstrateEmbedding()

	// 6. Type Assertions
	demonstrateTypeAssertions()

	// 7. Real-world Example
	realWorldExample()

	fmt.Println("\n=== All examples completed! ===")
}

// =============================================================================
// 1. STRUCTS BASICS
// =============================================================================

// Struct definition (like a Java class without methods)
type Person struct {
	Name string // Exported (public) - starts with capital
	Age  int
	city string // Unexported (private) - starts with lowercase
}

// Constructor pattern (by convention, not enforced)
func NewPerson(name string, age int, city string) *Person {
	return &Person{
		Name: name,
		Age:  age,
		city: city,
	}
}

func demonstrateStructs() {
	fmt.Println("--- 1. Structs ---")

	// Different ways to create structs
	p1 := Person{Name: "Alice", Age: 25, city: "NYC"}
	fmt.Printf("p1: %+v\n", p1)

	// Pointer to struct
	p2 := &Person{Name: "Bob", Age: 30}
	fmt.Printf("p2: %+v\n", p2)

	// Using new (zero values)
	p3 := new(Person)
	p3.Name = "Charlie"
	fmt.Printf("p3: %+v\n", p3)

	// Using constructor
	p4 := NewPerson("Diana", 28, "SF")
	fmt.Printf("p4: %+v\n", p4)

	// Accessing fields
	fmt.Printf("%s is %d years old\n", p1.Name, p1.Age)

	// Go automatically dereferences pointers
	fmt.Printf("%s is %d years old\n", p2.Name, p2.Age) // no need for p2->Name

	fmt.Println()
}

// =============================================================================
// 2. METHODS (Value vs Pointer Receivers)
// =============================================================================

// Value receiver - receives a copy
func (p Person) Greet() string {
	return fmt.Sprintf("Hi, I'm %s, %d years old", p.Name, p.Age)
}

// Value receiver - CANNOT modify original
func (p Person) TryHaveBirthday() {
	p.Age++ // Only modifies the copy!
}

// Pointer receiver - CAN modify original
func (p *Person) HaveBirthday() {
	p.Age++
}

// Pointer receiver - best practice for methods that read large structs
func (p *Person) GetInfo() string {
	return fmt.Sprintf("%s from %s", p.Name, p.city)
}

func demonstrateMethods() {
	fmt.Println("--- 2. Methods (Value vs Pointer Receivers) ---")

	alice := Person{Name: "Alice", Age: 25, city: "NYC"}

	// Value receiver
	fmt.Println(alice.Greet())

	// Try to modify with value receiver (won't work)
	alice.TryHaveBirthday()
	fmt.Printf("After TryHaveBirthday: Age = %d (unchanged!)\n", alice.Age)

	// Modify with pointer receiver (works!)
	alice.HaveBirthday()
	fmt.Printf("After HaveBirthday: Age = %d (changed!)\n", alice.Age)

	// Go auto-converts between value and pointer
	bob := &Person{Name: "Bob", Age: 30, city: "LA"}
	fmt.Println(bob.Greet()) // Go calls (*bob).Greet()

	fmt.Println()
}

// =============================================================================
// 3. INTERFACES (Implicit Implementation)
// =============================================================================

// Define interfaces (behaviors)
type Speaker interface {
	Speak() string
}

type Mover interface {
	Move() string
}

// Animal interface composes other interfaces
type Animal interface {
	Speaker
	Mover
	Info() string
}

// Dog struct
type Dog struct {
	Name  string
	Breed string
}

// Dog implements Speaker by having Speak() method - no "implements" keyword!
func (d Dog) Speak() string {
	return "Woof!"
}

func (d Dog) Move() string {
	return "Running on four legs"
}

func (d Dog) Info() string {
	return fmt.Sprintf("%s is a %s", d.Name, d.Breed)
}

// Cat struct
type Cat struct {
	Name string
}

func (c Cat) Speak() string {
	return "Meow!"
}

func (c Cat) Move() string {
	return "Prowling silently"
}

func (c Cat) Info() string {
	return fmt.Sprintf("Cat named %s", c.Name)
}

// Function that accepts interface (polymorphism!)
func makeItSpeak(s Speaker) {
	fmt.Printf("  Animal says: %s\n", s.Speak())
}

func animalInfo(a Animal) {
	fmt.Printf("  Info: %s\n", a.Info())
	fmt.Printf("  Speaks: %s\n", a.Speak())
	fmt.Printf("  Moves: %s\n", a.Move())
}

func demonstrateInterfaces() {
	fmt.Println("--- 3. Interfaces ---")

	dog := Dog{Name: "Buddy", Breed: "Golden Retriever"}
	cat := Cat{Name: "Whiskers"}

	// Both implement Speaker
	makeItSpeak(dog)
	makeItSpeak(cat)

	// Both implement Animal
	fmt.Println("\nAnimal interface:")
	animalInfo(dog)
	fmt.Println()
	animalInfo(cat)

	// Slice of interfaces
	speakers := []Speaker{dog, cat}
	fmt.Println("\nAll speakers:")
	for _, s := range speakers {
		fmt.Printf("  %s\n", s.Speak())
	}

	fmt.Println()
}

// =============================================================================
// 4. COMPOSITION (vs Inheritance)
// =============================================================================

// Base functionality
type Engine struct {
	Horsepower int
	Type       string
}

func (e Engine) Start() string {
	return fmt.Sprintf("Starting %s engine (%d HP)", e.Type, e.Horsepower)
}

func (e Engine) Stop() string {
	return "Engine stopped"
}

// Composition - Car HAS an Engine
type Car struct {
	Brand  string
	Model  string
	Engine Engine // Explicit field
}

func (c Car) Drive() string {
	return fmt.Sprintf("Driving %s %s", c.Brand, c.Model)
}

func demonstrateComposition() {
	fmt.Println("--- 4. Composition ---")

	car := Car{
		Brand: "Toyota",
		Model: "Camry",
		Engine: Engine{
			Horsepower: 200,
			Type:       "V6",
		},
	}

	// Access composed methods through field
	fmt.Println(car.Engine.Start())
	fmt.Println(car.Drive())
	fmt.Println(car.Engine.Stop())

	fmt.Println()
}

// =============================================================================
// 5. EMBEDDING (Method Promotion)
// =============================================================================

// Base struct
type Vehicle struct {
	Brand string
	Year  int
}

func (v Vehicle) Info() string {
	return fmt.Sprintf("%d %s", v.Year, v.Brand)
}

func (v Vehicle) Honk() string {
	return "Beep beep!"
}

// Motorcycle embeds Vehicle (anonymous field)
type Motorcycle struct {
	Vehicle // Embedded - fields and methods promoted!
	CCs     int
}

// Can override promoted methods
func (m Motorcycle) Honk() string {
	return "VROOM VROOM!"
}

func (m Motorcycle) Wheelie() string {
	return "Doing a wheelie!"
}

// Truck also embeds Vehicle
type Truck struct {
	Vehicle
	BedLength int
}

func demonstrateEmbedding() {
	fmt.Println("--- 5. Embedding ---")

	// Create motorcycle
	bike := Motorcycle{
		Vehicle: Vehicle{Brand: "Harley", Year: 2023},
		CCs:     1200,
	}

	// Promoted fields from Vehicle
	fmt.Printf("Brand: %s, Year: %d\n", bike.Brand, bike.Year)

	// Promoted method from Vehicle
	fmt.Println(bike.Info())

	// Overridden method
	fmt.Println(bike.Honk()) // Uses Motorcycle's version

	// Motorcycle's own method
	fmt.Println(bike.Wheelie())

	// Create truck
	truck := Truck{
		Vehicle:   Vehicle{Brand: "Ford", Year: 2022},
		BedLength: 6,
	}

	fmt.Printf("\n%s\n", truck.Info())
	fmt.Println(truck.Honk()) // Uses Vehicle's version

	fmt.Println()
}

// =============================================================================
// 6. TYPE ASSERTIONS AND TYPE SWITCHES
// =============================================================================

func demonstrateTypeAssertions() {
	fmt.Println("--- 6. Type Assertions ---")

	// interface{} (or 'any') can hold any type
	var anything interface{}

	anything = 42
	describeValue(anything)

	anything = "Hello"
	describeValue(anything)

	anything = true
	describeValue(anything)

	anything = Dog{Name: "Rex", Breed: "Labrador"}
	describeValue(anything)

	// Type assertion
	anything = "Go is awesome"
	str, ok := anything.(string)
	if ok {
		fmt.Printf("Successfully got string: %s (length: %d)\n", str, len(str))
	}

	// Unsafe type assertion (panics if wrong)
	// num := anything.(int) // Would panic!

	fmt.Println()
}

// Type switch - checking multiple types
func describeValue(value interface{}) {
	switch v := value.(type) {
	case int:
		fmt.Printf("Integer: %d (doubled: %d)\n", v, v*2)
	case string:
		fmt.Printf("String: '%s' (length: %d)\n", v, len(v))
	case bool:
		fmt.Printf("Boolean: %t\n", v)
	case Dog:
		fmt.Printf("Dog: %s speaks '%s'\n", v.Name, v.Speak())
	default:
		fmt.Printf("Unknown type: %T\n", v)
	}
}

// =============================================================================
// 7. REAL-WORLD EXAMPLE: Shape Calculator
// =============================================================================

// Shape interface (small, focused)
type Shape interface {
	Area() float64
	Perimeter() float64
}

// Stringer interface (from fmt package)
// type Stringer interface {
//     String() string
// }

// Rectangle
type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

func (r Rectangle) String() string {
	return fmt.Sprintf("Rectangle(%.1f x %.1f)", r.Width, r.Height)
}

// Circle
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

func (c Circle) String() string {
	return fmt.Sprintf("Circle(radius: %.1f)", c.Radius)
}

// Triangle
type Triangle struct {
	A, B, C float64 // Three sides
}

func (t Triangle) Area() float64 {
	// Heron's formula
	s := t.Perimeter() / 2
	return math.Sqrt(s * (s - t.A) * (s - t.B) * (s - t.C))
}

func (t Triangle) Perimeter() float64 {
	return t.A + t.B + t.C
}

func (t Triangle) String() string {
	return fmt.Sprintf("Triangle(%.1f, %.1f, %.1f)", t.A, t.B, t.C)
}

// Function that works with any Shape (polymorphism)
func printShapeInfo(s Shape) {
	// Type assertion to check if implements fmt.Stringer
	if stringer, ok := s.(fmt.Stringer); ok {
		fmt.Printf("\nShape: %s\n", stringer.String())
	} else {
		fmt.Printf("\nShape: %T\n", s)
	}

	fmt.Printf("  Area: %.2f\n", s.Area())
	fmt.Printf("  Perimeter: %.2f\n", s.Perimeter())
}

func realWorldExample() {
	fmt.Println("--- 7. Real-World Example: Shapes ---")

	// Create different shapes
	rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 7}
	triangle := Triangle{A: 3, B: 4, C: 5}

	// Store in slice of interface (polymorphism!)
	shapes := []Shape{rect, circle, triangle}

	// Process all shapes the same way
	totalArea := 0.0
	for _, shape := range shapes {
		printShapeInfo(shape)
		totalArea += shape.Area()
	}

	fmt.Printf("\nTotal area of all shapes: %.2f\n", totalArea)

	fmt.Println()
}

// =============================================================================
// BONUS: Common Interface Patterns
// =============================================================================

// 1. Reader/Writer pattern (io.Reader, io.Writer from stdlib)
type DataProcessor interface {
	Process(data []byte) ([]byte, error)
}

// 2. Repository pattern (common in web apps)
type UserRepository interface {
	GetByID(id int) (*Person, error)
	Save(user *Person) error
	Delete(id int) error
}

// 3. Service pattern
type NotificationService interface {
	Send(to string, message string) error
}

// In tests, you'd create mock implementations!
