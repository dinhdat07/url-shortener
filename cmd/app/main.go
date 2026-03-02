package main

import (
	"log"
	"net/http"
	"url-shortener/internal/api"
)

func main() {
	server := api.NewRouter()
	err := http.ListenAndServe(":8080", server)
	if err != nil {
		log.Fatal("Error creating server on 8080:", err)
	}
}
