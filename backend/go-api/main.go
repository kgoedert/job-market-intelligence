package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

type ServerResponse struct {
	Status      string `json:"status"`
	Application string `json:"application"`
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", getHealthHandler)
	mux.HandleFunc("POST /health", postHealthHandler)

	log.Fatal(http.ListenAndServe(":8080", mux))
}

func getHealthHandler(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := ServerResponse{Status: "ok", Application: "job-market-intelligence"}
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Error encoding health response: %v", err)
	}
}

func postHealthHandler(w http.ResponseWriter, req *http.Request) {
	io.WriteString(w, "Health check received!")
}
