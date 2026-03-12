package repository

import (
	"database/sql"
	"ticket-system/internal/config"
	"ticket-system/internal/models"
)

func CreateUser(name, email, passwordHash string) (int, error) {
	res, err := config.DB.Exec(
		`INSERT INTO users (user_name, email, password_hash) VALUES (?,?,?)`,
		name, email, passwordHash,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func GetUserByEmail(email string) (models.User, error) {
	var u models.User
	err := config.DB.QueryRow(
		`SELECT user_id, user_name, email, password_hash, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&u.ID, &u.Name, &u.Email, &u.PasswordHash, &u.CreatedAt)
	if err == sql.ErrNoRows {
		return models.User{}, sql.ErrNoRows
	}
	return u, err
}

