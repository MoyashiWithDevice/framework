package main
import (
	"fmt"
	"net/http"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, Go HTTP Server!")
}
func uploadHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "upload failed...")
}