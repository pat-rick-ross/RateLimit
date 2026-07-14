package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// Visitor tracks the rate-limiting data for a single client
type Visitor struct {
	LastSeen time.Time
	Count    int
}

// RateLimiter wraps our map and a mutex to make it safe for concurrent use
type RateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*Visitor
}

// Global instance of our rate limiter
var limiter = RateLimiter{
	visitors: make(map[string]*Visitor),
}

func publicHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "Welcome to the public API! No restrictions here.\n")
}

func secureHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Extract the client's IP address from the request
	ip := r.RemoteAddr

	// 2. Lock the map before reading/writing to ensure safety
	limiter.mu.Lock()

	// 3. Unlock the map automatically when this handler function finishes
	defer limiter.mu.Unlock()

	// 4. Check if we've seen this IP before
	v, exists := limiter.visitors[ip]
	if !exists {
		// First time seeing this visitor
		limiter.visitors[ip] = &Visitor{
			LastSeen: time.Now(),
			Count:    1,
		}
		log.Printf("New visitor registered: %s\n", ip)
	} else {
		// Returning visitor, update their stats
		v.LastSeen = time.Now()
		v.Count++
		log.Printf("Visitor %s has hit the secure endpoint %d times\n", ip, v.Count)
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Welcome to the secure API! Your current request count is: %d\n", limiter.visitors[ip].Count)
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
