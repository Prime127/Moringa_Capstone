package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Book defines the structure of our data
type Book struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

func getBooks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Static data for the example
	books := []Book{
		{ID: "1", Title: "The Go Programming Language", Author: "Alan Donovan"},
		{ID: "2", Title: "Clean Code", Author: "Robert Martin"},
		{ID: "3", Title: "Moringa AI Capstone Guide", Author: "Derrick Muteithia"},
	}

	json.NewEncoder(w).Encode(books)
}

func main() {
	http.HandleFunc("/books", getBooks)

	fmt.Println("Server starting at :8080...")
	fmt.Println("Access API at: http://localhost:8080/books")
	
	http.ListenAndServe(":8080", nil)
}