package main

import (
	"log"

	"513-back-service/config"
	"513-back-service/src/controllers"
	"513-back-service/src/models"
	"513-back-service/src/repository"
	"513-back-service/src/routes"
	"513-back-service/src/useCase"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	// Database
	dbConn, err := config.SetupDB()

	if err != nil {
		log.Fatal(err)
	}

	err = dbConn.AutoMigrate(
		&models.Usuario{},
	)

	// Repository
	userRepository := repository.NewUserRepository(dbConn)

	// UseCase
	userUsecase := useCase.NewUserUseCase(userRepository)

	// Controller
	userController := controllers.NewUserController(userUsecase)

	// API Group
	api := server.Group("/api")

	// Routes
	routes.UserRoutes(api, userController)

	log.Println("Servidor iniciado em http://localhost:8080")

	if err := server.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
