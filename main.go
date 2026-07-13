package main

import (
	"fmt"
	"log"
	"net/http"
)

func publicHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Welcome to the public API! No restrictions here.\n")
}

func secureHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Welcome to the public API! This is the endpoint we will limit later.\n")

}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/public", publicHandler)
	mux.HandleFunc("/api/secure", secureHandler)

	log.Println("Server is starting on port 8080...")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
