package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"

	"ticket-system/internal/middleware"
	"ticket-system/internal/models"
	"ticket-system/internal/repository"
	"ticket-system/internal/service"
)

func CreateTicket(w http.ResponseWriter, r *http.Request) {

	var ticket models.Ticket

	if err := json.NewDecoder(r.Body).Decode(&ticket); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	if ticket.Title == "" || ticket.Description == "" || ticket.Priority == "" || ticket.Department == "" {
		http.Error(w, "title, description, priority, and department are required", http.StatusBadRequest)
		return
	}

	// Normalize and validate department so that it always matches one of the
	// known departments in the system.
	if dept, ok := models.NormalizeDepartment(ticket.Department); ok {
		ticket.Department = dept
	} else {
		http.Error(w, "invalid department", http.StatusBadRequest)
		return
	}

	// New tickets start without an admin comment and OPEN status by default
	// if the caller didn't provide an explicit status.
	if ticket.Status == "" {
		ticket.Status = "OPEN"
	}

	ticket.CreatedBy = middleware.AccountID(r)

	ticketNumber, err := service.CreateTicket(ticket)

	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	ticket.TicketNumber = ticketNumber

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"message":       "Ticket created",
		"ticket_number": ticketNumber,
	})
}

func ListMyTickets(w http.ResponseWriter, r *http.Request) {
	userID := middleware.AccountID(r)
	tickets, err := repository.ListTicketsByUser(userID)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tickets)
}

func GetMyTicket(w http.ResponseWriter, r *http.Request) {
	ticketNumber := mux.Vars(r)["id"] // Route param is still {id}

	t, err := repository.GetTicketByNumber(ticketNumber)
	if err != nil {
		http.Error(w, "ticket not found", http.StatusNotFound)
		return
	}

	if t.CreatedBy != middleware.AccountID(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(t)
}

func AdminListTickets(w http.ResponseWriter, r *http.Request) {
	dept := middleware.Department(r)
	if dept == "" {
		http.Error(w, "missing admin department", http.StatusForbidden)
		return
	}

	status := r.URL.Query().Get("status")
	priority := r.URL.Query().Get("priority")
	sortBy := r.URL.Query().Get("sort")

	tickets, err := repository.ListTicketsByDepartment(dept, status, priority, sortBy)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tickets)
}

type adminUpdateTicketRequest struct {
	Status       string `json:"status"`
	AdminComment string `json:"admin_comment"`
}

func AdminUpdateTicket(w http.ResponseWriter, r *http.Request) {
	ticketNumber := mux.Vars(r)["id"]

	var body adminUpdateTicketRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	if body.Status == "" {
		http.Error(w, "missing status", http.StatusBadRequest)
		return
	}

	dept := middleware.Department(r)
	if dept == "" {
		http.Error(w, "missing admin department", http.StatusForbidden)
		return
	}

	// Ensure admin can only act on tickets in their department.
	t, err := repository.GetTicketByNumber(ticketNumber)
	if err != nil {
		http.Error(w, "ticket not found", http.StatusNotFound)
		return
	}
	if t.Department != dept {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	adminID := middleware.AccountID(r)

	// Update the ticket status and store the latest admin comment.
	if err := repository.UpdateTicketByAdminWithComment(ticketNumber, body.Status, body.AdminComment, adminID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"message": "ticket updated"})
}
