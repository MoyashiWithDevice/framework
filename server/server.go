package main

import (
	"fmt"
	"log"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Go HTTP Server!")
}
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "upload failed...")
}

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/upload", uploadHandler)

	fmt.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}