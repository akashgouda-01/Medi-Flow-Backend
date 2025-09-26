package routes

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

// RegisterPatientRoutes registers patient-related routes to the router
func RegisterPatientRoutes(router *gin.Engine) {
	router.GET("/patients", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "List of patients"})
	})
}
