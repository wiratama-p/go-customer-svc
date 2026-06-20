package main

import (
	"go-customer-svc/database"
	"go-customer-svc/internal/handler"
	"go-customer-svc/internal/repository"
	"go-customer-svc/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	routeEngine := gin.Default()

	DB := database.Connect()

	migrate := database.NewMigrate(DB)
	migrate.Run()

	customerRepository := repository.NewCustomerRepository(DB)
	customerService := service.NewCustomerService(customerRepository)
	customerHandler := handler.NewCustomerHandler(customerService)
	customerHandler.RegisterRoute(routeEngine)

	err := routeEngine.Run(":8080")
	if err != nil {
		log.Panic("Error running server", err)
		return
	}
}
