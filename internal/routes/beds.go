package routes

import (
	"mediflow/backend/internal/api"
	"github.com/gin-gonic/gin"
)

// RegisterBedRoutes sets up the routes for beds.
func RegisterBedRoutes(router *gin.RouterGroup, bedAPI *api.BedAPI) {
	router.GET("/beds", bedAPI.GetAllBeds)
	// Add other bed routes here, e.g., POST, PUT
}