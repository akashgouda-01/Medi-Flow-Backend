package main

import (
	"mediflow/backend/internal/api"
	"mediflow/backend/internal/controllers"
	"mediflow/backend/internal/db"
	"mediflow/backend/internal/middleware"
	"mediflow/backend/internal/repositories"
	"mediflow/backend/internal/routes"
	"mediflow/backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// Apply global middleware first
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggingMiddleware())

	// 1. Connect to the database
	database := db.ConnectDB()

	// 2. Initialize layers for each feature (Dependency Injection)
	// Beds
	bedRepo := repositories.NewBedRepository(database)
	bedService := services.NewBedService(bedRepo)
	bedAPI := api.NewBedAPI(bedService)

	// Patients
	// patientRepo := repositories.NewPatientRepository(database)
	// You will need to create the patient service and api files next
	// patientService := services.NewPatientService(patientRepo) 
	// patientAPI := api.NewPatientAPI(patientService)     

	// Wards
	// wardRepo := repositories.NewWardRepository(database)
	// You will need to create the ward service and api files next
	// wardService := services.NewWardService(wardRepo) 
	// wardAPI := api.NewWardAPI(wardService)     

	// 3. Define Route Groups
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/register", controllers.Register())
		authRoutes.POST("/login", controllers.Login())
	}

	apiRoutes := router.Group("/api")
	apiRoutes.Use(middleware.AuthMiddleware())
	{
		// 4. Register all routes
		routes.RegisterBedRoutes(apiRoutes, bedAPI)
		// routes.RegisterPatientRoutes(apiRoutes, patientAPI) 
		// routes.RegisterWardRoutes(apiRoutes, wardAPI)     
	}

	// 5. Start the server
	router.Run("localhost:8080")
}