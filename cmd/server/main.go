package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		fmt.Println(r.Method)
	})

	log.Println("server starting... port 8080")
	http.ListenAndServe(":8080", mux)
}
