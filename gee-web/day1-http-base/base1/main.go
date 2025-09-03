package main

import (
	"fmt"
	"log"
	"net/http"
)

// indexHandler responds with the request URL Path/
func indexHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "URL.Path = %q\n", r.URL.Path)
}

// helloHandler responds with
func helloHandler(w http.ResponseWriter, r *http.Request) {
	for k, v := range r.Header {
		fmt.Fprintf(w, "Header[%q] = %q\n", k, v)
	}
}

func main() {
	// Use a dedicated serveMux instead of DefaultServeMux
	// http.HandleFunc("/", indexHandler)
	// http.HandleFunc("/hello", helloHandler)
	// Serve Multiplexer，意思是“父无多路复用器”）。
	mux := http.NewServeMux()
	mux.HandleFunc("/", indexHandler)
	mux.HandleFunc("/hello", helloHandler)

	addr := ":9999"
	log.Printf("Server is listening on %s\n", addr)

	// Start the server
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("server stoped with error: %s\n", err)
	}
}
