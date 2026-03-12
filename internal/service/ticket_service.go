package service

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"ticket-system/internal/models"
	"ticket-system/internal/repository"
)

func generateTicketNumber() string {
	b := make([]byte, 4)
	rand.Read(b)
	return "TKT-" + strings.ToUpper(hex.EncodeToString(b))
}

func CreateTicket(ticket models.Ticket) (string, error) {

	ticket.Status = "OPEN"
	ticket.TicketNumber = generateTicketNumber()

	err := repository.CreateTicket(ticket)
	return ticket.TicketNumber, err
}
