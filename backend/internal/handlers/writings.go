package handlers

import (
	"log"
	"net/http"
	"strconv"

	"english-datpmt-api/internal/database"

	"github.com/gin-gonic/gin"
)

// WritingHandler handles writing-related API requests
type WritingHandler struct {
	db *database.DB
}

// NewWritingHandler creates a new writing handler
func NewWritingHandler(db *database.DB) *WritingHandler {
	return &WritingHandler{db: db}
}

// GetWriting handles GET /api/v1/writings?id=...
func (h *WritingHandler) GetWriting(c *gin.Context) {
	idStr := c.Query("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id parameter is required"})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id parameter"})
		return
	}

	writing, err := h.db.GetWritingByID(id)
	if err != nil {
		log.Printf("Error fetching writing ID %d: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, writing)
}

// GetIELTSWriting handles GET /api/v1/ielts/writings?id=...
func (h *WritingHandler) GetIELTSWriting(c *gin.Context) {
	idStr := c.Query("id")
	if idStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "id parameter is required"})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id parameter"})
		return
	}

	writing, err := h.db.GetIELTSWritingByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, writing)
}
