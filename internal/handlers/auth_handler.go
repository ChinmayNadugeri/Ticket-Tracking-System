package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strings"

	"ticket-system/internal/models"
	"ticket-system/internal/repository"
	"ticket-system/pkg/utils"
)

type registerRequest struct {
	Role       string `json:"role"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Department string `json:"department"`
}

type loginRequest struct {
	Role       string `json:"role"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Department string `json:"department"`
}

func Register(w http.ResponseWriter, r *http.Request) {
	var body registerRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	body.Role = strings.ToLower(strings.TrimSpace(body.Role))
	body.Email = strings.TrimSpace(body.Email)
	body.Name = strings.TrimSpace(body.Name)

	if body.Role != "user" && body.Role != "admin" {
		http.Error(w, "role must be user or admin", http.StatusBadRequest)
		return
	}
	if body.Email == "" || body.Password == "" || body.Name == "" {
		http.Error(w, "missing required fields", http.StatusBadRequest)
		return
	}
	if body.Role == "admin" {
		dept, ok := models.NormalizeDepartment(body.Department)
		if !ok {
			http.Error(w, "admin department is required and must be valid", http.StatusBadRequest)
			return
		}
		body.Department = dept
	}

	hash, err := utils.HashPassword(body.Password)
	if err != nil {
		http.Error(w, "failed to hash password", http.StatusInternalServerError)
		return
	}

	var accountID int
	extra := map[string]any{}

	switch body.Role {
	case "user":
		accountID, err = repository.CreateUser(body.Name, body.Email, hash)
	case "admin":
		accountID, err = repository.CreateAdmin(body.Name, body.Email, hash, body.Department)
		extra["department"] = body.Department
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	token, err := utils.GenerateToken(accountID, body.Role, extra)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":      token,
		"role":       body.Role,
		"account_id": accountID,
	})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var body loginRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	body.Role = strings.ToLower(strings.TrimSpace(body.Role))
	body.Email = strings.TrimSpace(body.Email)
	body.Department = strings.TrimSpace(body.Department)

	if body.Role != "user" && body.Role != "admin" {
		http.Error(w, "role must be user or admin", http.StatusBadRequest)
		return
	}
	if body.Email == "" || body.Password == "" {
		http.Error(w, "missing email or password", http.StatusBadRequest)
		return
	}

	var (
		accountID int
		hash      string
		extra     = map[string]any{}
	)

	switch body.Role {
	case "user":
		u, err := repository.GetUserByEmail(body.Email)
		if err == sql.ErrNoRows {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		accountID = u.ID
		hash = u.PasswordHash
	case "admin":
		a, err := repository.GetAdminByEmail(body.Email)
		if err == sql.ErrNoRows {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		accountID = a.ID
		hash = a.PasswordHash

		// When logging in as admin, the client must select the department.
		// Ensure that the chosen department matches the admin's configured
		// department record so that they can only operate within that scope.
		if body.Department == "" {
			http.Error(w, "department is required for admin login", http.StatusBadRequest)
			return
		}
		normalized, ok := models.NormalizeDepartment(body.Department)
		if !ok || strings.ToLower(normalized) != strings.ToLower(a.Department) {
			http.Error(w, "invalid department for this admin", http.StatusUnauthorized)
			return
		}

		extra["department"] = a.Department
	}

	if !utils.CheckPassword(body.Password, hash) {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := utils.GenerateToken(accountID, body.Role, extra)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"token":      token,
		"role":       body.Role,
		"account_id": accountID,
	})
}

