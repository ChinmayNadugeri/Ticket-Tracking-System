package models

import "time"

type User struct {
	ID           int       `json:"user_id"`
	Name         string    `json:"user_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

