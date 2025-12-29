package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Task struct {
	ID          int       `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Done        bool      `json:"done"`
	CreatedAt   time.Time `json:"created_at"`
}

type App struct {
	mu     sync.RWMutex
	tasks  map[string][]Task
	nextID map[string]int
}

var app = &App{
	tasks:  make(map[string][]Task),
	nextID: make(map[string]int),
}

func (a *App) getUserTasks(apiKey string) []Task {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.tasks[apiKey]
}

func (a *App) addTask(apiKey, title, desc string) Task {
	a.mu.Lock()
	defer a.mu.Unlock()

	id := a.nextID[apiKey]
	if id == 0 {
		id = 1
	}

	task := Task{
		ID:          id,
		Title:       title,
		Description: desc,
		Done:        false,
		CreatedAt:   time.Now(),
	}

	a.tasks[apiKey] = append(a.tasks[apiKey], task)
	a.nextID[apiKey] = id + 1
	return task
}

func (a *App) toggleTask(apiKey string, id int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	tasks := a.tasks[apiKey]
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = !tasks[i].Done
			a.tasks[apiKey] = tasks
			return true
		}
	}
	return false
}

func (a *App) deleteTask(apiKey string, id int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()

	tasks := a.tasks[apiKey]
	for i := range tasks {
		if tasks[i].ID == id {
			a.tasks[apiKey] = append(tasks[:i], tasks[i+1:]...)
			return true
		}
	}
	return false
}

func createTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	desc := strings.TrimSpace(r.FormValue("description"))

	if title == "" || len(title) > 100 {
		http.Error(w, "Invalid title", http.StatusBadRequest)
		return
	}

	task := app.addTask(apiKey, title, desc)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func listTasks(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	tasks := app.getUserTasks(apiKey)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

func toggleTask(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if app.toggleTask(apiKey, id) {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Task not found", http.StatusNotFound)
	}
}

func deleteTask(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")
	if apiKey == "" {
		http.Error(w, "API key required", http.StatusUnauthorized)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	if app.deleteTask(apiKey, id) {
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Task not found", http.StatusNotFound)
	}
}

func main() {
	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			createTask(w, r)
		case "GET":
			listTasks(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PATCH":
			toggleTask(w, r)
		case "DELETE":
			deleteTask(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("ToDo API на :8080")
	http.ListenAndServe(":8080", nil)
}
