// internal/handlers/user.go
package handlers

import (
	"encoding/json"
	"go-multidb-app/internal/models"
	"go-multidb-app/internal/tenant"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

// UserHandler now routes based on the HTTP method
func UserHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ListUsers(w, r)
	case http.MethodPost:
		CreateUser(w, r)
	case http.MethodDelete:
		DeleteUser(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// CreateUser creates a new user in the current tenant's database.
func CreateUser(w http.ResponseWriter, r *http.Request) {
	db := tenant.GetDB(r.Context())
	if db == nil {
		http.Error(w, "Database connection not found", http.StatusInternalServerError)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if result := db.Create(&user); result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

// ListUsers lists all users from the current tenant's database.
func ListUsers(w http.ResponseWriter, r *http.Request) {
	db := tenant.GetDB(r.Context())
	if db == nil {
		http.Error(w, "Database connection not found", http.StatusInternalServerError)
		return
	}

	var users []models.User
	if result := db.Find(&users); result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

// DeleteUser deletes a user by ID from the current tenant's database.
func DeleteUser(w http.ResponseWriter, r *http.Request) {
	db := tenant.GetDB(r.Context())
	if db == nil {
		http.Error(w, "Database connection not found", http.StatusInternalServerError)
		return
	}

	vars := mux.Vars(r)
	idStr, ok := vars["id"]
	if !ok {
		http.Error(w, "User ID is required in URL", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid user ID format", http.StatusBadRequest)
		return
	}

	result := db.Delete(&models.User{}, id)
	if result.Error != nil {
		http.Error(w, result.Error.Error(), http.StatusInternalServerError)
		return
	}

	if result.RowsAffected == 0 {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
