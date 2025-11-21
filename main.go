package main

import (
	"database/sql"
	"fmt"
	"go-warmup-bookshop/internal/service"
	"go-warmup-bookshop/internal/store"
	"go-warmup-bookshop/internal/transport"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Conection to SQLite3
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	// Create table if not exists
	q := `
			CREATE TABLE IF NOT EXISTS books (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			author TEXT NOT NULL
		)
	`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}
	// Inject dependencies
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	BookHandler := transport.New(bookService)

	// Configure routes
	http.HandleFunc("/books", BookHandler.HandleBooks)
	http.HandleFunc("/books/:id", BookHandler.HandleBookById)

	fmt.Println("⚡⚡⚡Server running on PORT:8080⚡⚡⚡")
	fmt.Println("📚 API Endpoints:")
	fmt.Println(" GET 		/books		- Obtain all books")
	fmt.Println(" POST 		/books/		- Create a new book")
	fmt.Println(" GET 		/books/{id}	- Obtain a specific book")
	fmt.Println(" PUT 		/books/{id}	- Update a specific book")
	fmt.Println(" DELETE 	/books/{id}	- Delete a specific book")

	// Start and Lisen server
	log.Fatal(http.ListenAndServe(":8080", nil))
}
