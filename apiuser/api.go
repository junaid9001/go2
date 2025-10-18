package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type User struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func main() {
	http.HandleFunc("/api/user", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			return
		}

		var user User
		err := json.NewDecoder(r.Body).Decode(&user)

		if err != nil {
			fmt.Fprintln(w, "something went wrong")
			return
		}

		fmt.Fprintf(w, "data recieved succefully \n, name is %v, age is %v", user.Name, user.Age)
		fmt.Printf("name %v, age %v", user.Name, user.Age)
	})

	http.ListenAndServe(":8080", nil)
}
