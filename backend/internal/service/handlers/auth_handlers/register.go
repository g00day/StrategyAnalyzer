package authhandlers

import (
	"analyzer-backend/internal/adapter/db/repos"
	"encoding/json"
	"fmt"
	"net/http"

	db "analyzer-backend/internal/adapter/db"

	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	Login    string `json:"login"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Password string `json:"password"`
}

type RegisterResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func RegistrationHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req RegisterRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{Status: "error", Message: "Invalid JSON payload"})
		return
	}

	if req.Login == "" || req.Email == "" || req.Password == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(RegisterResponse{Status: "error", Message: "All fields (login, email, password) are required"})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(RegisterResponse{Status: "error", Message: "Failed to process password"})
		return
	}

	ui := repos.UserInstance{
		Username:     req.Login,
		PasswordHash: string(hashedPassword),
		Email:        req.Email,
		Name:         req.Name,
		Surname:      req.Surname,
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(RegisterResponse{Status: "error", Message: "Failed to get database connection"})
		return
	}
	defer dbConn.Close(r.Context())

	u := repos.User{DBConn: dbConn}
	uid, err := u.Create(ui)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(RegisterResponse{Status: "error", Message: "Failed to create user"})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(RegisterResponse{
		Status:  "success",
		Message: fmt.Sprintf("Successfully registered user with id: %v", uid),
	})
}
