package repository

import (
	"database/sql"
	"ticket-system/internal/config"
	"ticket-system/internal/models"
)

func CreateAdmin(name, email, passwordHash, department string) (int, error) {
	res, err := config.DB.Exec(
		`INSERT INTO admins (admin_name, email, password_hash, department) VALUES (?,?,?,?)`,
		name, email, passwordHash, department,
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

func GetAdminByEmail(email string) (models.Admin, error) {
	var a models.Admin
	err := config.DB.QueryRow(
		`SELECT admin_id, admin_name, email, password_hash, department FROM admins WHERE email = ?`,
		email,
	).Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &a.Department)
	if err == sql.ErrNoRows {
		return models.Admin{}, sql.ErrNoRows
	}
	return a, err
}

func GetAdminByID(id int) (models.Admin, error) {
	var a models.Admin
	err := config.DB.QueryRow(
		`SELECT admin_id, admin_name, email, password_hash, department FROM admins WHERE admin_id = ?`,
		id,
	).Scan(&a.ID, &a.Name, &a.Email, &a.PasswordHash, &a.Department)
	if err == sql.ErrNoRows {
		return models.Admin{}, sql.ErrNoRows
	}
	return a, err
}

