package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	// Initialize storage
	storage := NewInMemoryStorage()

	// Create API handlers
	api := NewAPI(storage)

	// Setup routes
	http.HandleFunc("/tasks", api.tasksHandler)
	http.HandleFunc("/tasks/", api.taskHandler) // Note the trailing slash

	// Start server
	port := "8080"
	fmt.Printf("🚀 Server starting on http://localhost:%s\n", port)
	fmt.Println("📚 Endpoints:")
	fmt.Println("  GET    /tasks       - List all tasks")
	fmt.Println("  POST   /tasks       - Create task")
	fmt.Println("  GET    /tasks/:id   - Get task by ID")
	fmt.Println("  PUT    /tasks/:id   - Update task")
	fmt.Println("  DELETE /tasks/:id   - Delete task")
	fmt.Println("\n💡 Example:")
	fmt.Println("  curl http://localhost:8080/tasks")
	fmt.Println(`  curl -X POST http://localhost:8080/tasks -d '{"title":"Learn Go","description":"Complete study project"}'`)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
