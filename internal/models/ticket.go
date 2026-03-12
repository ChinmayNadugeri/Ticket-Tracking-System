package models

import "time"

type Ticket struct {
	ID           int       `json:"-"`
	TicketNumber string    `json:"ticket_number"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Status       string    `json:"status"`
	Priority     string    `json:"priority"`
	Department   string    `json:"department"`
	CreatedBy    int       `json:"created_by"`
	AssignedTo   *int      `json:"assigned_to,omitempty"`
	AdminComment string    `json:"admin_comment"`
	CreatedAt    time.Time `json:"created_at"`
}
