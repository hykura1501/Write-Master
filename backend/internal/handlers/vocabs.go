package handlers

import (
	"log"
	"net/http"
	"strconv"

	"english-datpmt-api/internal/database"

	"github.com/gin-gonic/gin"
)

// VocabHandler handles vocabulary-related API requests
type VocabHandler struct {
	db *database.DB
}

// NewVocabHandler creates a new vocab handler
func NewVocabHandler(db *database.DB) *VocabHandler {
	return &VocabHandler{db: db}
}

// GetWritingVocabs handles GET /api/v1/writings/vocab?id=...
func (h *VocabHandler) GetWritingVocabs(c *gin.Context) {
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

	vocabs, err := h.db.GetWritingVocabs(id)
	if err != nil {
		log.Printf("Error fetching vocabularies for writing ID %d: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vocabs)
}

// GetIELTSWritingVocabs handles GET /api/v1/ielts/writings/vocab?id=...
func (h *VocabHandler) GetIELTSWritingVocabs(c *gin.Context) {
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

	vocabs, err := h.db.GetIELTSWritingVocabs(id)
	if err != nil {
		log.Printf("Error fetching vocabularies for IELTS writing ID %d: %v", id, err)
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, vocabs)
}

