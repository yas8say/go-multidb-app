// cmd/server/main.go
package main

import (
	"fmt"
	"go-multidb-app/internal/db"
	"go-multidb-app/internal/handlers"
	"go-multidb-app/internal/tenant"
	"log"
	"net/http"

	"github.com/gorilla/mux" // <-- Import mux
)

func main() {
	// 1. Initialize the DB manager (no changes here)
	dbManager, err := db.NewDBManager("configs/tenants.yaml")
	if err != nil {
		log.Fatalf("Failed to initialize DB manager: %v", err)
	}

	// 2. Run auto-migrations for all tenants (no changes here)
	if err := dbManager.AutoMigrateAll(); err != nil {
		log.Fatalf("Failed to run auto-migrations: %v", err)
	}

	// 3. Set up router and middleware with gorilla/mux
	r := mux.NewRouter() // <-- Use gorilla/mux router

	// Create a subrouter that applies the tenant middleware
	tenantRouter := r.PathPrefix("/users").Subrouter()
	tenantRouter.Use(tenant.Middleware(dbManager))

	// Define routes for the subrouter
	tenantRouter.HandleFunc("", handlers.UserHandler).Methods(http.MethodGet, http.MethodPost)
	tenantRouter.HandleFunc("/{id}", handlers.UserHandler).Methods(http.MethodDelete) // <-- New DELETE route

	// 4. Start the server
	port := 8080
	fmt.Printf("Server listening on :%d\n", port)
	// Use the gorilla/mux router 'r' instead of the standard mux
	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
