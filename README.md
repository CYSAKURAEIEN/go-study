# Go 学习项目 - 面向 Java 开发者

欢迎来到全面的 Go 学习之旅！本项目专为从 Java 转向 Go 的开发者设计。

## 前置要求
- 具备 Java 基础知识
- 已安装 Go（版本 1.20+）
- 代码编辑器（推荐使用 VS Code 并安装 Go 扩展）

## 为什么 Java 开发者要学 Go？

| 方面 | Java | Go |
|--------|------|-----|
| 编译 | JVM 字节码 | 原生二进制文件 |
| 内存管理 | GC（复杂） | GC（更简单、高效） |
| 并发 | 线程、synchronized | Goroutines、channels |
| 继承 | 基于类 | 基于组合 |
| 错误处理 | 异常 | 显式错误值 |
| 构建速度 | 较慢 | 非常快 |
| 部署 | JAR/WAR 文件 | 单个二进制文件 |

## 学习路径

### 模块 1：基础知识（从这里开始！）
**位置：** `01-basics/`
- 变量和常量
- 基本类型（对比 Java 原始类型）
- 函数（多返回值！）
- 指针（比 C 简单，与 Java 引用不同）
- **练习：** 构建一个简单的计算器

### 模块 2：控制结构与错误处理
**位置：** `02-control-structures/`
- if/else、switch（比 Java 更强大）
- 循环（只有 `for`，但功能多样）
- Defer、panic、recover
- 错误处理模式（没有 try-catch！）
- **练习：** 带错误处理的文件处理器

### 模块 3：结构体与接口
**位置：** `03-structs-interfaces/`
- 结构体（对比 Java 类）
- 方法（值接收器 vs 指针接收器）
- 接口（隐式实现！）
- 组合优于继承
- **练习：** 设计一个简单的 OOP 系统

### 模块 4：并发编程
**位置：** `04-concurrency/`
- Goroutines（对比 Java 线程）
- Channels（消息传递）
- Select 语句
- Sync 包（Mutex、WaitGroup）
- **练习：** 并发网页爬虫

### 模块 5：包与模块
**位置：** `05-packages/`
- 包的组织
- Go 模块（go.mod）
- 导入和导出
- 第三方依赖
- **练习：** 多包应用程序

### 模块 6：测试
**位置：** `06-testing/`
- 编写测试（`*_test.go`）
- 表驱动测试
- 基准测试
- 测试覆盖率
- **练习：** 为之前的练习编写测试套件

### 模块 7：实战项目 - REST API
**位置：** `07-rest-api/`
- HTTP 服务器（net/http）
- 路由和中间件
- JSON 处理
- 数据库集成
- **项目：** 构建完整的 CRUD API

## 开始使用

1. **初始化项目：**
   ```bash
   cd go-study
   go mod init github.com/yourusername/go-study
   ```

2. **从模块 1 开始：**
   ```bash
   cd 01-basics
   go run main.go
   ```

3. **查看每个模块的 README** - 它们包含：
   - 与 Java 对比的概念解释
   - 代码示例
   - 带解决方案的练习
   - 常见陷阱

## 需要记住的与 Java 的关键区别

1. **没有类**：Go 使用结构体和组合
2. **没有继承**：使用接口和嵌入代替
3. **没有异常**：错误是值（返回它们！）
4. **没有 Null**：谨慎使用零值和指针
5. **没有泛型**（Go 1.18 之前）：使用接口或代码生成
6. **导出名称**：大写字母 = public，小写字母 = private
7. **多返回值**：特别是 (value, error) 模式

## 推荐学习计划

- **第 1 周**：模块 1-2（基础知识与控制结构）
- **第 2 周**：模块 3（结构体与接口）
- **第 3 周**：模块 4（并发编程）
- **第 4 周**：模块 5-6（包与测试）
- **第 5-6 周**：模块 7（REST API 项目）

## 额外资源

- 官方 Go 教程：https://go.dev/tour/
- Effective Go：https://go.dev/doc/effective_go
- Go by Example：https://gobyexample.com/
- Go 标准库：https://pkg.go.dev/std

## 给 Java 开发者的建议

1. **拥抱简洁**：Go 有意设计了更少的特性
2. **思考组合**：不要试图重建 Java 的继承
3. **信任工具**：`gofmt`、`go vet`、`golint`
4. **阅读标准库**：它干净且符合习惯用法
5. **写 Go，而不是 Java**：不要把 Java 模式强加到 Go 中

## 运行示例

每个模块都有可运行的示例：
```bash
cd <模块目录>
go run main.go
```

## 熟能生巧

每个模块包括：
- 带注释的示例
- 练习（带提示）
- 解决方案（在 `solutions/` 子目录中）
- 额外练习的挑战

祝学习愉快！记住：Go 的设计理念是简洁和高效。享受学习之旅！
