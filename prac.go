/*package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			fmt.Fprintln(w, "hello hhh")
		}

		if r.Method == http.MethodPost {
			w.Header().Set("Content-Type", "application/json")

			fmt.Fprintln(w, `{"haa":"kiii"}`)

		}
	})
	http.ListenAndServe(":5000", nil)

}
