package main

import (
	"net/http"
	"sexto_projeto/handlers"
)

func main() {
	http.HandleFunc("/working", handlers.Working)
	http.HandleFunc("/health", handlers.Health)
	http.ListenAndServe(":8080", nil)
}
