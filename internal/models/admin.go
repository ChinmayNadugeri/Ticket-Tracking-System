package models

type Admin struct {
	ID           int    `json:"admin_id"`
	Name         string `json:"admin_name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Department   string `json:"department"`
}

