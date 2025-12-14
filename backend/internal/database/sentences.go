package database

import (
	"database/sql"
	"fmt"

	"english-datpmt-api/internal/models"
)

// GetSentencesByLevelAndCategory retrieves sentences by level and category
func (db *DB) GetSentencesByLevelAndCategory(levelID, categoryID int) ([]models.APISentenceResponse, error) {
	var rows *sql.Rows
	var err error

	if categoryID > 0 {
		rows, err = db.conn.Query(`
			SELECT id, text
			FROM sentences
			WHERE level_id = $1 AND category_id = $2
			ORDER BY id
		`, levelID, categoryID)
	} else {
		rows, err = db.conn.Query(`
			SELECT id, text
			FROM sentences
			WHERE level_id = $1
			ORDER BY id
		`, levelID)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get sentences: %w", err)
	}
	defer rows.Close()

	sentences := []models.APISentenceResponse{}
	for rows.Next() {
		var sentence models.APISentenceResponse
		if err := rows.Scan(&sentence.ID, &sentence.Text); err != nil {
			return nil, fmt.Errorf("failed to scan sentence: %w", err)
		}
		sentences = append(sentences, sentence)
	}

	return sentences, nil
}

// GetLevelIDBySlug retrieves level ID by slug
func (db *DB) GetLevelIDBySlug(slug string) (*int, error) {
	var id int
	err := db.conn.QueryRow(`
		SELECT id
		FROM levels
		WHERE slug = $1
	`, slug).Scan(&id)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get level ID: %w", err)
	}

	return &id, nil
}

// GetCategoryIDBySlug retrieves category ID by slug
func (db *DB) GetCategoryIDBySlug(slug string) (*int, error) {
	var id int
	err := db.conn.QueryRow(`
		SELECT id
		FROM categories
		WHERE slug = $1
	`, slug).Scan(&id)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get category ID: %w", err)
	}

	return &id, nil
}

// GetCategoryIDByID retrieves category ID by ID (for direct ID lookup)
func (db *DB) GetCategoryIDByID(id int) (*int, error) {
	var categoryID int
	err := db.conn.QueryRow(`
		SELECT id
		FROM categories
		WHERE id = $1
	`, id).Scan(&categoryID)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get category ID: %w", err)
	}

	return &categoryID, nil
}

