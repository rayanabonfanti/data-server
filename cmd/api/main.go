package main

import (
	"log"

	"data-server/internal/delivery/http/handler"
	"data-server/internal/delivery/http/router"
	"data-server/internal/infrastructure/database"
	"data-server/internal/repository/sqlite"
	"data-server/internal/usecase"
)

func main() {
	// Infrastructure Layer
	db, err := database.NewSQLiteDB("api.db")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Repository Layer
	eventRepo := sqlite.NewEventRepository(db.DB)
	userRepo := sqlite.NewUserRepository(db.DB)

	// Use Case Layer
	eventUseCase := usecase.NewEventUseCase(eventRepo)
	userUseCase := usecase.NewUserUseCase(userRepo)

	// Delivery Layer
	eventHandler := handler.NewEventHandler(eventUseCase)
	userHandler := handler.NewUserHandler(userUseCase)

	// Setup Router
	r := router.SetupRouter(eventHandler, userHandler, eventUseCase)

	// Start Server
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
