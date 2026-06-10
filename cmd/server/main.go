package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Dharshan2208/ratelimiter-go/internal/limiter/tokenbucket"
	"github.com/Dharshan2208/ratelimiter-go/internal/middleware"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Different types of rate limiters implementation..")
}

func main() {
	// implementing token bucket for now
	limiter := tokenbucket.New(5, 1)
	mux := http.NewServeMux()

	mux.Handle("/", middleware.RateLimit(limiter)(http.HandlerFunc(homeHandler)))

	port := ":8080"
	log.Printf("Server starting on port %s", port)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start error : %v", err)
	}
}
