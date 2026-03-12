package repository

import (
	"database/sql"
	"ticket-system/internal/config"
	"ticket-system/internal/models"
)

func CreateTicket(ticket models.Ticket) error {

	query := `
	INSERT INTO tickets
	(ticket_number,title,description,status,priority,department,created_by,admin_comment)
	VALUES (?,?,?,?,?,?,?,?)
	`

	_, err := config.DB.Exec(
		query,
		ticket.TicketNumber,
		ticket.Title,
		ticket.Description,
		ticket.Status,
		ticket.Priority,
		ticket.Department,
		ticket.CreatedBy,
		ticket.AdminComment,
	)

	return err
}

func ListTicketsByUser(userID int) ([]models.Ticket, error) {
	rows, err := config.DB.Query(
		`SELECT ticket_number, title, description, status, priority,
       department, created_by, assigned_to, admin_comment, created_at
FROM tickets
WHERE created_by = ?
ORDER BY
CASE priority
    WHEN 'High'     THEN 1
    WHEN 'Medium'   THEN 2
    WHEN 'Low'      THEN 3
END,
created_at ASC;`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Ticket
	for rows.Next() {
		var t models.Ticket
		var assigned sql.NullInt64
		if err := rows.Scan(&t.TicketNumber, &t.Title, &t.Description, &t.Status, &t.Priority, &t.Department, &t.CreatedBy, &assigned, &t.AdminComment, &t.CreatedAt); err != nil {
			return nil, err
		}
		if assigned.Valid {
			v := int(assigned.Int64)
			t.AssignedTo = &v
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func GetTicketByNumber(ticketNumber string) (models.Ticket, error) {
	var t models.Ticket
	var assigned sql.NullInt64
	err := config.DB.QueryRow(
		`SELECT ticket_number, title, description, status, priority, department, created_by, assigned_to, admin_comment, created_at
		 FROM tickets
		 WHERE ticket_number = ?`,
		ticketNumber,
	).Scan(&t.TicketNumber, &t.Title, &t.Description, &t.Status, &t.Priority, &t.Department, &t.CreatedBy, &assigned, &t.AdminComment, &t.CreatedAt)
	if err != nil {
		return models.Ticket{}, err
	}
	if assigned.Valid {
		v := int(assigned.Int64)
		t.AssignedTo = &v
	}
	return t, nil
}

func ListTicketsByDepartment(department, status, priority, sortBy string) ([]models.Ticket, error) {
	query := `
		SELECT ticket_number, title, description, status, priority, department, created_by, assigned_to, admin_comment, created_at
		FROM tickets
		WHERE department = ?
	`
	args := []any{department}

	if status != "" && status != "All" {
		query += " AND status = ?"
		args = append(args, status)
	}

	if priority != "" && priority != "All" {
		query += " AND priority = ?"
		args = append(args, priority)
	}

	switch sortBy {
	case "priority_asc":
		query += `
		 ORDER BY
		 CASE priority
			 WHEN 'High'     THEN 1
			 WHEN 'Medium'   THEN 2
			 WHEN 'Low'      THEN 3
		 END,
		 created_at ASC`
	case "created_asc":
		query += " ORDER BY created_at ASC"
	case "created_desc":
		query += " ORDER BY created_at DESC"
	default:
		query += " ORDER BY created_at DESC"
	}

	rows, err := config.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.Ticket
	for rows.Next() {
		var t models.Ticket
		var assigned sql.NullInt64
		if err := rows.Scan(&t.TicketNumber, &t.Title, &t.Description, &t.Status, &t.Priority, &t.Department, &t.CreatedBy, &assigned, &t.AdminComment, &t.CreatedAt); err != nil {
			return nil, err
		}
		if assigned.Valid {
			v := int(assigned.Int64)
			t.AssignedTo = &v
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func UpdateTicketByAdmin(ticketNumber string, status string, adminID int) error {
	_, err := config.DB.Exec(
		`UPDATE tickets SET status = ?, assigned_to = ? WHERE ticket_number = ?`,
		status, adminID, ticketNumber,
	)
	return err
}

// UpdateTicketByAdminWithComment updates the ticket status, assigns it to the
// acting admin, and stores the latest admin comment for the ticket.
func UpdateTicketByAdminWithComment(ticketNumber string, status, adminComment string, adminID int) error {
	_, err := config.DB.Exec(
		`UPDATE tickets SET status = ?, assigned_to = ?, admin_comment = ? WHERE ticket_number = ?`,
		status, adminID, adminComment, ticketNumber,
	)
	return err
}
