# Go Study Project - For Java Developers

Welcome to your comprehensive Go learning journey! This project is specifically designed for Java developers transitioning to Go.

## Prerequisites
- Basic understanding of Java
- Go installed on your machine (version 1.20+)
- A code editor (VS Code with Go extension recommended)

## Why Go for Java Developers?

| Aspect | Java | Go |
|--------|------|-----|
| Compilation | JVM bytecode | Native binary |
| Memory Management | GC (complex) | GC (simpler, efficient) |
| Concurrency | Threads, synchronized | Goroutines, channels |
| Inheritance | Class-based | Composition-based |
| Error Handling | Exceptions | Explicit error values |
| Build Speed | Slower | Very fast |
| Deployment | JAR/WAR files | Single binary |

## Learning Path

### Module 1: Basics (Start Here!)
**Location:** `01-basics/`
- Variables and constants
- Basic types (vs Java primitives)
- Functions (multiple return values!)
- Pointers (simpler than C, different from Java references)
- **Exercise:** Build a simple calculator

### Module 2: Control Structures & Error Handling
**Location:** `02-control-structures/`
- if/else, switch (more powerful than Java)
- Loops (only `for`, but versatile)
- Defer, panic, recover
- Error handling patterns (no try-catch!)
- **Exercise:** File processor with error handling

### Module 3: Structs & Interfaces
**Location:** `03-structs-interfaces/`
- Structs (vs Java classes)
- Methods (value vs pointer receivers)
- Interfaces (implicit implementation!)
- Composition over inheritance
- **Exercise:** Design a simple OOP system

### Module 4: Concurrency
**Location:** `04-concurrency/`
- Goroutines (vs Java threads)
- Channels (message passing)
- Select statement
- Sync package (Mutex, WaitGroup)
- **Exercise:** Concurrent web scraper

### Module 5: Packages & Modules
**Location:** `05-packages/`
- Package organization
- Go modules (go.mod)
- Importing and exporting
- Third-party dependencies
- **Exercise:** Multi-package application

### Module 6: Testing
**Location:** `06-testing/`
- Writing tests (`*_test.go`)
- Table-driven tests
- Benchmarks
- Test coverage
- **Exercise:** Test suite for previous exercises

### Module 7: Practical Project - REST API
**Location:** `07-rest-api/`
- HTTP server (net/http)
- Routing and middleware
- JSON handling
- Database integration
- **Project:** Build a complete CRUD API

## Getting Started

1. **Initialize the project:**
   ```bash
   cd go-study
   go mod init github.com/yourusername/go-study
   ```

2. **Start with Module 1:**
   ```bash
   cd 01-basics
   go run main.go
   ```

3. **Follow the README in each module** - they contain:
   - Concepts explained with Java comparisons
   - Code examples
   - Exercises with solutions
   - Common pitfalls

## Key Differences from Java to Remember

1. **No Classes**: Go uses structs and composition
2. **No Inheritance**: Interfaces and embedding instead
3. **No Exceptions**: Errors are values (return them!)
4. **No Null**: Use zero values and pointers carefully
5. **No Generics** (pre-Go 1.18): Use interfaces or code generation
6. **Exported Names**: Capital letter = public, lowercase = private
7. **Multiple Return Values**: Especially for (value, error) pattern

## Recommended Study Schedule

- **Week 1**: Modules 1-2 (Basics & Control)
- **Week 2**: Module 3 (Structs & Interfaces)
- **Week 3**: Module 4 (Concurrency)
- **Week 4**: Modules 5-6 (Packages & Testing)
- **Week 5-6**: Module 7 (REST API Project)

## Additional Resources

- Official Go Tour: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- Go by Example: https://gobyexample.com/
- Go Standard Library: https://pkg.go.dev/std

## Tips for Java Developers

1. **Embrace simplicity**: Go intentionally has fewer features
2. **Think composition**: Don't try to recreate Java's inheritance
3. **Trust the tools**: `gofmt`, `go vet`, `golint`
4. **Read standard library**: It's clean and idiomatic
5. **Write Go, not Java**: Don't force Java patterns into Go

## Running Examples

Each module has runnable examples:
```bash
cd <module-directory>
go run main.go
```

## Practice Makes Perfect

Each module includes:
- Commented examples
- Exercises (with hints)
- Solutions (in `solutions/` subdirectory)
- Challenges for extra practice

Happy learning! Remember: Go is designed for simplicity and productivity. Enjoy the journey!
