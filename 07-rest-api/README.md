# 模块 7：REST API 项目

构建一个完整的 REST API 来实践你所学的一切！

## 项目：任务管理器 API

一个简单的 CRUD API，用于管理任务。

## 功能

- 创建、读取、更新、删除任务
- JSON 请求/响应
- 正确的错误处理
- 内存存储（无需数据库）
- HTTP 路由
- 中间件（日志记录）

## 端点

```
GET    /tasks          - List all tasks
GET    /tasks/:id      - Get task by ID
POST   /tasks          - Create new task
PUT    /tasks/:id      - Update task
DELETE /tasks/:id      - Delete task
```

## 任务结构

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Complete Go study project",
  "completed": false,
  "created_at": "2024-01-01T10:00:00Z"
}
```

## 文件

- `main.go` - 入口点，路由
- `handlers.go` - HTTP 处理器
- `models.go` - 数据结构
- `storage.go` - 内存存储

## 运行

```bash
cd 07-rest-api
go run .

# Test with curl:
curl http://localhost:8080/tasks
curl -X POST http://localhost:8080/tasks \
  -d '{"title":"Buy milk","description":"From store"}'
```

## 应用的概念

1. **Structs** - Task 模型
2. **Interfaces** - Storage 接口
3. **Methods** - HTTP 处理器
4. **Error Handling** - 正确的错误响应
5. **JSON** - 编码/解码
6. **HTTP** - net/http 包
7. **Concurrency** - 使用 mutex 的线程安全存储

## 扩展想法

1. 添加身份验证
2. 连接到 PostgreSQL
3. 添加过滤和分页
4. 为处理器编写测试
5. 添加 Docker 支持
6. 部署到云端

一切都在这里汇集！
