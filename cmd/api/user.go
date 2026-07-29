package main

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gnol-aig/gocial/internal/store"
	"golang.org/x/crypto/bcrypt"
)

func (app *application) createUserHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var user store.User
	err := json.NewDecoder(r.Body).Decode(&user)

	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(user.Username) == "" ||
		strings.TrimSpace(user.Email) == "" ||
		len(strings.TrimSpace(user.Password)) < 8 {

		http.Error(w, "Invalid user input", http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Failed to encrypt password", http.StatusInternalServerError)
	}
	user.Password = string(hashedPassword)

	err = app.store.Users.Create(r.Context(), &user)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
