package main

import (
	"log"
	"net/http"

	"shortener/internal/app"
	"shortener/internal/storage"
)

const (
	serverAddr = ":8080"
	baseURL    = "http://localhost:8080"
)

func main() {
	store := storage.NewMemoryStorage()
	handler := app.New(store, baseURL)

	log.Printf("server started on %s", serverAddr)
	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatal(err)
	}
}
