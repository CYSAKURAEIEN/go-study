package main

import (
	"errors"
	"sync"
	"time"
)

// Storage interface defines methods for task storage
type Storage interface {
	GetAll() []*Task
	GetByID(id int) (*Task, error)
	Create(title, description string) *Task
	Update(id int, updates UpdateTaskRequest) (*Task, error)
	Delete(id int) error
}

// InMemoryStorage implements Storage with an in-memory map
type InMemoryStorage struct {
	mu      sync.RWMutex
	tasks   map[int]*Task
	nextID  int
}

// NewInMemoryStorage creates a new in-memory storage
func NewInMemoryStorage() *InMemoryStorage {
	storage := &InMemoryStorage{
		tasks:  make(map[int]*Task),
		nextID: 1,
	}

	// Add some sample data
	storage.Create("Learn Go Basics", "Complete modules 1-2")
	storage.Create("Build REST API", "Complete module 7")

	return storage
}

// GetAll returns all tasks
func (s *InMemoryStorage) GetAll() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// GetByID returns a task by ID
func (s *InMemoryStorage) GetByID(id int) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, errors.New("task not found")
	}
	return task, nil
}

// Create creates a new task
func (s *InMemoryStorage) Create(title, description string) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task := &Task{
		ID:          s.nextID,
		Title:       title,
		Description: description,
		Completed:   false,
		CreatedAt:   time.Now(),
	}

	s.tasks[s.nextID] = task
	s.nextID++

	return task
}

// Update updates a task
func (s *InMemoryStorage) Update(id int, updates UpdateTaskRequest) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, errors.New("task not found")
	}

	// Apply updates
	if updates.Title != nil {
		task.Title = *updates.Title
	}
	if updates.Description != nil {
		task.Description = *updates.Description
	}
	if updates.Completed != nil {
		task.Completed = *updates.Completed
	}

	return task, nil
}

// Delete deletes a task
func (s *InMemoryStorage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return errors.New("task not found")
	}

	delete(s.tasks, id)
	return nil
}
