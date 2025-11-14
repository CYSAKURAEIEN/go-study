# Module 7: REST API Project

Build a complete REST API to practice everything you've learned!

## Project: Task Manager API

A simple CRUD API for managing tasks.

## Features

- Create, Read, Update, Delete tasks
- JSON request/response
- Proper error handling
- In-memory storage (no database needed)
- HTTP routing
- Middleware (logging)

## Endpoints

```
GET    /tasks          - List all tasks
GET    /tasks/:id      - Get task by ID
POST   /tasks          - Create new task
PUT    /tasks/:id      - Update task
DELETE /tasks/:id      - Delete task
```

## Task Structure

```json
{
  "id": 1,
  "title": "Learn Go",
  "description": "Complete Go study project",
  "completed": false,
  "created_at": "2024-01-01T10:00:00Z"
}
```

## Files

- `main.go` - Entry point, routing
- `handlers.go` - HTTP handlers
- `models.go` - Data structures
- `storage.go` - In-memory storage

## Running

```bash
cd 07-rest-api
go run .

# Test with curl:
curl http://localhost:8080/tasks
curl -X POST http://localhost:8080/tasks \
  -d '{"title":"Buy milk","description":"From store"}'
```

## Concepts Applied

1. **Structs** - Task model
2. **Interfaces** - Storage interface
3. **Methods** - HTTP handlers
4. **Error Handling** - Proper error responses
5. **JSON** - Encoding/decoding
6. **HTTP** - net/http package
7. **Concurrency** - Thread-safe storage with mutex

## Extension Ideas

1. Add authentication
2. Connect to PostgreSQL
3. Add filtering and pagination
4. Write tests for handlers
5. Add Docker support
6. Deploy to cloud

This is where it all comes together!
