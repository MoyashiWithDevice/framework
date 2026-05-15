package main
import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/upload", uploadHandler)

	fmt.Printf("Server running at https://localhost\n")
	log.Fatal(http.ListenAndServeTLS(":443", ".cert/cert.pem", ".cert/key.pem", nil))
}