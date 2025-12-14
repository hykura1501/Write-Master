package handlers

import (
	"net/http"
	"strconv"

	"english-datpmt-api/internal/database"
	"english-datpmt-api/internal/models"

	"github.com/gin-gonic/gin"
)

// SentenceHandler handles sentence-related API requests
type SentenceHandler struct {
	db *database.DB
}

// NewSentenceHandler creates a new sentence handler
func NewSentenceHandler(db *database.DB) *SentenceHandler {
	return &SentenceHandler{db: db}
}

// GetSentences handles POST /api/v2/sentences
// Expected form data: level=beginner&category=1 or level=beginner&category=law-justice
func (h *SentenceHandler) GetSentences(c *gin.Context) {
	level := c.PostForm("level")
	if level == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "level parameter is required"})
		return
	}

	// Get level ID
	levelID, err := h.db.GetLevelIDBySlug(level)
	if err != nil || levelID == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid level"})
		return
	}

	// Get category (can be ID or slug)
	categoryStr := c.PostForm("category")
	var categoryID *int

	if categoryStr != "" {
		// Try to parse as integer first
		if catID, err := strconv.Atoi(categoryStr); err == nil {
			// It's an integer, validate it exists
			catIDPtr, err := h.db.GetCategoryIDByID(catID)
			if err != nil || catIDPtr == nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category ID"})
				return
			}
			categoryID = catIDPtr
		} else {
			// It's a slug, get ID by slug
			catIDPtr, err := h.db.GetCategoryIDBySlug(categoryStr)
			if err != nil || catIDPtr == nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid category slug"})
				return
			}
			categoryID = catIDPtr
		}
	}

	// Get sentences
	var sentencesList []models.APISentenceResponse
	var getErr error

	if categoryID != nil {
		sentencesList, getErr = h.db.GetSentencesByLevelAndCategory(*levelID, *categoryID)
	} else {
		sentencesList, getErr = h.db.GetSentencesByLevelAndCategory(*levelID, 0)
	}

	if getErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": getErr.Error()})
		return
	}

	c.JSON(http.StatusOK, sentencesList)
}
