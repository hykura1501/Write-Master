package handlers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// GetWritingsList handles GET /api/v1/writings/list
func (h *WritingHandler) GetWritingsList(c *gin.Context) {
	// Parse query parameters
	levelID := parseIntParam(c, "level_id")
	typeID := parseIntParam(c, "type_id")
	categoryID := parseIntParam(c, "category_id")
	limit := parseIntParamWithDefault(c, "limit", 50)
	offset := parseIntParamWithDefault(c, "offset", 0)

	// Get items and total count
	items, err := h.db.GetWritingsList(levelID, typeID, categoryID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalItems, err := h.db.GetWritingsCount(levelID, typeID, categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate total pages
	totalPages := (totalItems + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	// Convert items to response format
	itemsResponse := make([]map[string]interface{}, len(items))
	for i, item := range items {
		itemsResponse[i] = map[string]interface{}{
			"id":       item.ID,
			"title":    item.Title,
			"category": getStringValue(item.Category),
			"level":    getStringValue(item.Level),
			"type":     getStringValue(item.Type),
			"status":   getStringValue(item.Status),
		}
	}

	// Build paginated response
	response := gin.H{
		"data": itemsResponse,
		"pagination": gin.H{
			"totalItems":  totalItems,
			"totalPages":  totalPages,
			"limit":       limit,
			"offset":      offset,
			"hasNext":     offset+limit < totalItems,
			"hasPrevious": offset > 0,
		},
	}

	c.JSON(http.StatusOK, response)
}

// GetIELTSWritingsList handles GET /api/v1/ielts/writings/list
func (h *WritingHandler) GetIELTSWritingsList(c *gin.Context) {
	// Parse query parameters
	levelID := parseIntParam(c, "level_id")
	typeID := parseIntParam(c, "type_id")
	categoryID := parseIntParam(c, "category_id")
	limit := parseIntParamWithDefault(c, "limit", 50)
	offset := parseIntParamWithDefault(c, "offset", 0)

	// Get items and total count
	items, err := h.db.GetIELTSWritingsList(levelID, typeID, categoryID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	totalItems, err := h.db.GetIELTSWritingsCount(levelID, typeID, categoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Calculate total pages
	totalPages := (totalItems + limit - 1) / limit
	if totalPages == 0 {
		totalPages = 1
	}

	// Convert items to response format
	itemsResponse := make([]map[string]interface{}, len(items))
	for i, item := range items {
		itemsResponse[i] = map[string]interface{}{
			"id":       item.ID,
			"title":    item.Title,
			"category": getStringValue(item.Category),
			"level":    getStringValue(item.Level),
			"type":     getStringValue(item.Type),
			"status":   getStringValue(item.Status),
		}
	}

	// Build paginated response
	response := gin.H{
		"data": itemsResponse,
		"pagination": gin.H{
			"totalItems":  totalItems,
			"totalPages":  totalPages,
			"limit":       limit,
			"offset":      offset,
			"hasNext":     offset+limit < totalItems,
			"hasPrevious": offset > 0,
		},
	}

	c.JSON(http.StatusOK, response)
}

// Helper functions
func parseIntParam(c *gin.Context, key string) *int {
	val := c.Query(key)
	if val == "" {
		return nil
	}
	if intVal, err := strconv.Atoi(val); err == nil {
		return &intVal
	}
	return nil
}

func parseIntParamWithDefault(c *gin.Context, key string, defaultValue int) int {
	val := c.Query(key)
	if val == "" {
		return defaultValue
	}
	if intVal, err := strconv.Atoi(val); err == nil {
		return intVal
	}
	return defaultValue
}

func getStringValue(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}
