# Module 5: Packages & Modules

Learn Go's package system and dependency management.

## Topics

1. Package basics
2. Importing packages
3. Go modules (go.mod)
4. Package organization
5. Internal packages
6. Popular third-party packages

## Package Basics

### Java vs Go

| Java | Go |
|------|-----|
| `package com.example.app;` | `package app` |
| One public class per file | Multiple types per file OK |
| Directory must match package | Package name should match directory |
| import java.util.List | import "fmt" |

### Creating a Package

```go
// File: mathutil/mathutil.go
package mathutil

// Exported function (Capital letter)
func Add(a, b int) int {
    return a + b
}

// Unexported function (lowercase)
func multiply(a, b int) int {
    return a * b
}
```

## Go Modules

Initialize a module:
```bash
go mod init github.com/username/project
```

This creates `go.mod`:
```
module github.com/username/project

go 1.20

require (
    github.com/gorilla/mux v1.8.0
)
```

## Package Organization

```
myproject/
├── go.mod
├── main.go
├── internal/          # Private packages
│   └── helper/
├── pkg/              # Public libraries
│   └── api/
└── cmd/              # Application entry points
    └── server/
```

## Popular Packages

- **HTTP Router:** `github.com/gorilla/mux`
- **Database:** `github.com/lib/pq` (PostgreSQL)
- **Testing:** `github.com/stretchr/testify`
- **JSON:** Built-in `encoding/json`
- **HTTP:** Built-in `net/http`

## Commands

```bash
go get package@version    # Add dependency
go mod tidy              # Clean up dependencies
go list -m all           # List dependencies
go mod vendor            # Vendor dependencies
```
