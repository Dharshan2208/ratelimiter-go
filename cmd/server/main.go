package main

import (
	"fmt"
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Different types of rate limiters implementation..")
}

func main() {
	http.HandleFunc("/", homeHandler)

	port := ":8080"
	log.Printf("Server starting on port %s", port)

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatalf("Server failed to start error : %v", err)
	}
}
