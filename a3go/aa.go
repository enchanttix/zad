package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var (
	users  = make(map[int]User)
	nextID = 10
)

func main() {

	http.HandleFunc("POST /users", func(w http.ResponseWriter, r *http.Request) {
		var u User
		if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}

		u.ID = nextID
		nextID++
		users[u.ID] = u

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(u)
	})

	http.HandleFunc("GET /users", func(w http.ResponseWriter, r *http.Request) {
		list := make([]User, 0, len(users))
		for _, u := range users {
			list = append(list, u)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(list)
	})
	http.HandleFunc("GET /users/", func(w http.ResponseWriter, r *http.Request) {

		idStr := r.URL.Path[len("/users/"):]
		id, err := strconv.Atoi(idStr)
		if err != nil || id == 0 {
			http.Error(w, "invalid id", http.StatusBadRequest)
			return
		}

		u, ok := users[id]
		if !ok {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(u)
	})
	http.ListenAndServe(":80", nil)
}
