package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/world", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World")
	})
	http.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello %s\n", r.URL.Query().Get("name"))
	})
	http.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]string{"message": "Hello"}
		json.NewEncoder(w).Encode(data)
	})
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFoundHandler().ServeHTTP(w, r)
	})
	http.ListenAndServe(":8080", nil)
}
