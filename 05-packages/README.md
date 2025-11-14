# 模块 5：Packages 与 Modules

学习 Go 的包系统和依赖管理。

## 主题

1. 包基础
2. 导入包
3. Go modules（go.mod）
4. 包组织
5. Internal 包
6. 流行的第三方包

## 包基础

### Java vs Go

| Java | Go |
|------|-----|
| `package com.example.app;` | `package app` |
| 每个文件一个公共类 | 每个文件多个类型可以 |
| 目录必须匹配包 | 包名应匹配目录 |
| import java.util.List | import "fmt" |

### 创建包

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

初始化一个模块：
```bash
go mod init github.com/username/project
```

这会创建 `go.mod`：
```
module github.com/username/project

go 1.20

require (
    github.com/gorilla/mux v1.8.0
)
```

## 包组织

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

## 流行的包

- **HTTP Router:** `github.com/gorilla/mux`
- **Database:** `github.com/lib/pq`（PostgreSQL）
- **Testing:** `github.com/stretchr/testify`
- **JSON:** 内置 `encoding/json`
- **HTTP:** 内置 `net/http`

## 命令

```bash
go get package@version    # Add dependency
go mod tidy              # Clean up dependencies
go list -m all           # List dependencies
go mod vendor            # Vendor dependencies
```
