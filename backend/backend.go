package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Args[1]

	handler := func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Response from backend on port %s\n", port)
	}

	http.HandleFunc("/", handler)

	log.Printf("Backend running on :%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
