package main

import (
	"log"

	"library-back-service/config"
	"library-back-service/src/controllers"
	"library-back-service/src/models"
	"library-back-service/src/repository"
	"library-back-service/src/routes"
	"library-back-service/src/useCase"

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
