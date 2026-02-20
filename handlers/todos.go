package handlers

import (
	"encoding/json"
	"net/http"
	"todo-app/models"
)

var todos = []models.Todo{} // временно в памяти

func HandleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		json.NewEncoder(w).Encode(todos)
	case http.MethodPost:
		var todo models.Todo
		json.NewDecoder(r.Body).Decode(&todo)
		todo.ID = len(todos) + 1
		todos = append(todos, todo)
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(todo)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}