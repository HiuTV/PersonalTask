package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

func main() {
	const address = "127.0.0.1:8080"
	log.Printf("Starting server at http://%s", address)
	log.Fatal(http.ListenAndServe(address, http.HandlerFunc(handleRequest)))
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)

	switch r.URL.Path {
	case "/", "/api/health", "/api/info":
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}
	default:
		http.NotFound(w, r)
		return
	}

	switch r.URL.Path {
	case "/":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><title>Task Manager</title><h1>Task Manager</h1><a href="/api/health">Check backend health</a></html>`)
	case "/api/health":
		writeJSON(w, map[string]string{"status": "OK", "message": "Backend is running"})
	case "/api/info":
		writeJSON(w, map[string]string{"name": "Task Manager", "version": "0.1.0", "environment": "local"})
	}
}

func writeJSON(w http.ResponseWriter, data map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Writing JSON failed: %v", err)
	}
}
