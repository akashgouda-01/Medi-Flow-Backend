package api

import (
	"mediflow/backend/internal/services"
	"net/http"
	"github.com/gin-gonic/gin"
)

// BedAPI handles API requests for beds.
type BedAPI struct {
	service *services.BedService
}

// NewBedAPI creates a new BedAPI handler.
func NewBedAPI(service *services.BedService) *BedAPI {
	return &BedAPI{service: service}
}

// GetAllBeds is the Gin handler for getting all beds.
func (api *BedAPI) GetAllBeds(c *gin.Context) {
	beds, err := api.service.GetAllBeds()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve beds"})
		return
	}
	c.JSON(http.StatusOK, beds)
}