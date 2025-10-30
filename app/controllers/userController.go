package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"server/app/models"

	"github.com/julienschmidt/httprouter"
)

func ListUsers(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	users := models.GetUser()

	err := json.NewEncoder(w).Encode(users)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func AddUser(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	var newUser models.AddNewUser
	err := json.NewDecoder(r.Body).Decode(&newUser)
	if err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(models.AddUser(newUser))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	fmt.Println("New user added:", newUser)
}