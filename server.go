package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	port := ":8000"
	fs := http.FileServer(http.Dir("."))

	// Wrapper to prevent aggressive browser caching while you edit files
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
		fs.ServeHTTP(w, r)
	})

	fmt.Printf("Serving site at http://localhost%s/index.html\n", port)
	fmt.Println("Press Ctrl+C in this terminal to stop the server.")

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
