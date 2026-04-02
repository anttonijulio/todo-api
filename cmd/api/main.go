package main

import (
	"log"
	"net/http"
	"pustaka-api/internal/db"
	"pustaka-api/internal/domain/todo"
	"pustaka-api/internal/httpx"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic(err.Error())
	}

	db, err := db.NewMysql()
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	repo := todo.NewRepository(db)
	service := todo.NewService(repo)
	handler := todo.NewHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("/todos", handler.Todos)
	mux.HandleFunc("/todos/", handler.TodoByID)

	wrapped := httpx.WithNotFound(mux)

	log.Fatal(http.ListenAndServe(":8080", wrapped))
}
