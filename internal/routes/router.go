package routes

import (
	"net/http"
	"ticket-system/internal/handlers"
	"ticket-system/internal/middleware"

	"github.com/gorilla/mux"
)

func SetupRouter() *mux.Router {

	router := mux.NewRouter()

	api := router.PathPrefix("/api").Subrouter()

	api.HandleFunc("/auth/register", handlers.Register).Methods("POST")
	api.HandleFunc("/auth/login", handlers.Login).Methods("POST")

	api.Handle("/tickets", middleware.RequireAuth("user")(http.HandlerFunc(handlers.CreateTicket))).Methods("POST")
	api.Handle("/tickets", middleware.RequireAuth("user")(http.HandlerFunc(handlers.ListMyTickets))).Methods("GET")
	api.Handle("/tickets/{id}", middleware.RequireAuth("user")(http.HandlerFunc(handlers.GetMyTicket))).Methods("GET")

	api.Handle("/admin/tickets", middleware.RequireAuth("admin")(http.HandlerFunc(handlers.AdminListTickets))).Methods("GET")
	api.Handle("/admin/tickets/{id}", middleware.RequireAuth("admin")(http.HandlerFunc(handlers.AdminUpdateTicket))).Methods("PATCH")

	router.PathPrefix("/").Handler(
		http.FileServer(http.Dir("./frontend/")),
	)
	return router
}
