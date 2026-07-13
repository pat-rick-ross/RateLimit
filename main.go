package main

import (
	"fmt"
	"log"
	"net/http"
)

//publicHandler handles requests to the public endpoint
func publicHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Welcome to the public API! No restrictions here.\n")
}

//secureHandler handles requests to the protected endpoint
func secureHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Welcome to the public API! This is the endpoint we will limit later.\n")

}

func main() {
	mux := http.NewServeMux()

	//Route handlers
	mux.HandleFunc("/api/public", publicHandler)
	mux.HandleFunc("/api/secure", secureHandler)

	log.Println("Server is starting on port 8080...")

	//start the HTTP server on port 8080 using custom router
	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
