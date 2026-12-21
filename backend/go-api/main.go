package main

import (
	"io"
	"log"
	"net/http"
)

func main() {

	getHealthJobsHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "Health Check Successful!")
	}

	postHealthJobsHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "Health check received!")
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", getHealthJobsHandler)
	mux.HandleFunc("POST /health", postHealthJobsHandler)

	log.Fatal(http.ListenAndServe(":8080", mux))

}
