package main

import (
	"log"
	"net/http"
	"todo-app/handlers"
	"todo-app/middleware"
)

func main() {
	middleware := middleware.CorsMiddleware()
	http.Handle("/tasks", middleware.Handler(http.HandlerFunc(handlers.HandleTodos)))

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}