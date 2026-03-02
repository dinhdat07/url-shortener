package api

import "net/http"

func NewRouter() http.Handler {
	server := http.NewServeMux()
	server.HandleFunc("/shorten", shortenUrl) //POST
	server.HandleFunc("/{code}", redirectUrl) //GET
	return server
}
