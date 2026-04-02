package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"tipsytracker-api/models"
	"tipsytracker-api/repository"
)

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received login request in HandleLogin()")

	byteData, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("Error trying to login user", "err", err)
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}

	var loginData map[string]string
	err = json.Unmarshal(byteData, &loginData)

	if err != nil {
		slog.Error("Error trying to unmarshall user login info", "err", err)
		http.Error(w, "error parsing request JSON", http.StatusBadRequest)
		return
	}

	email := loginData["email"]
	password := loginData["password"]

	fmt.Println("email: " + email)
	fmt.Println("password: " + password)

	isLoginValid, name, phone := repository.CheckLogin(r.Context(), email, password)

	if !isLoginValid {
		slog.Info("email, name, phone, password: " + email + " " + name + " " + phone + " " + password)
		slog.Error("Error trying to login", "err", err)
		http.Error(w, "Invalid login and/or password", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"user": map[string]string{
			"name":  name,
			"email": email,
			"phone": phone,
		},
		"token": "jwt-temp-token",
	})
}

func HandleSignUp(w http.ResponseWriter, r *http.Request) {
	slog.Info("Received signup request in HandleSignUp()")

	byteData, err := io.ReadAll(r.Body)

	if err != nil {
		slog.Error("Error trying to sign up user", "err", err)
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}

	var signUpInfo models.SignUpInfo
	err = json.Unmarshal(byteData, &signUpInfo)

	if err != nil {
		slog.Error("Error trying to unmarshall user sign up info", "err", err)
		http.Error(w, "error parsing request JSON", http.StatusBadRequest)
		return
	}

	// TODO: DELETE LATER
	fmt.Println("Name: " + signUpInfo.Name)
	fmt.Println("Email: " + signUpInfo.Email)
	fmt.Println("Phone: " + signUpInfo.Phone)
	fmt.Println("Password: " + signUpInfo.Password)

	// try to insert into users table
	err = repository.CreateNewUser(r.Context(), signUpInfo)
	if err != nil {
		slog.Error("Error trying to create new user", "err", err)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Email already exists",
		})

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"user": map[string]string{
			"name":  signUpInfo.Name,
			"email": signUpInfo.Email,
			"phone": signUpInfo.Phone,
		},
		"token": "jwt-temp-token",
	})
}
