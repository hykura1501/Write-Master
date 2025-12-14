package database

import (
	"database/sql"
	"fmt"
	"log"

	"english-datpmt-api/internal/models"
)

// GetWritingByID retrieves a writing by ID with all related data
func (db *DB) GetWritingByID(id int) (*models.APIWritingResponse, error) {
	// Get writing
	var writing models.APIWritingResponse
	var paragraph string
	err := db.conn.QueryRow(`
		SELECT id, title, paragraph
		FROM writings
		WHERE id = $1
	`, id).Scan(&writing.ID, &writing.Title, &paragraph)

	if err == sql.ErrNoRows {
		log.Printf("Writing ID %d not found in writings table, checking ielts_writings...", id)
		// Check if it exists in IELTS writings table
		var ieltsID int
		var ieltsTitle, ieltsParagraph string
		ieltsErr := db.conn.QueryRow(`
			SELECT id, title, paragraph
			FROM ielts_writings
			WHERE id = $1
		`, id).Scan(&ieltsID, &ieltsTitle, &ieltsParagraph)

		if ieltsErr == nil {
			// Found in IELTS writings, return error suggesting to use IELTS endpoint
			log.Printf("Writing ID %d found in ielts_writings table", id)
			return nil, fmt.Errorf("writing found in IELTS writings table, use /api/v1/ielts/writings?id=%d instead", id)
		}
		log.Printf("Writing ID %d not found in either writings or ielts_writings tables", id)
		return nil, fmt.Errorf("writing not found")
	}
	if err != nil {
		log.Printf("Error querying writing ID %d: %v", id, err)
		return nil, fmt.Errorf("failed to get writing: %w", err)
	}

	log.Printf("Successfully fetched writing ID %d", id)

	writing.Paragraph = paragraph

	// Get segments
	rows, err := db.conn.Query(`
		SELECT segment_text
		FROM writing_segments
		WHERE writing_id = $1
		ORDER BY segment_order
	`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get segments: %w", err)
	}
	defer rows.Close()

	writing.Segment = []string{}
	for rows.Next() {
		var segment string
		if err := rows.Scan(&segment); err != nil {
			return nil, fmt.Errorf("failed to scan segment: %w", err)
		}
		writing.Segment = append(writing.Segment, segment)
	}

	// Vocabs are now fetched separately via /api/v1/writings/vocab endpoint
	writing.Vocabs = []models.APIVocabularyResponse{}

	return &writing, nil
}

// GetIELTSWritingByID retrieves an IELTS writing by ID with all related data
func (db *DB) GetIELTSWritingByID(id int) (*models.APIIELTSWritingResponse, error) {
	// Get IELTS writing
	var writing models.APIIELTSWritingResponse
	var paragraph string
	err := db.conn.QueryRow(`
		SELECT id, title, paragraph
		FROM ielts_writings
		WHERE id = $1
	`, id).Scan(&writing.ID, &writing.Title, &paragraph)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("ielts writing not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get ielts writing: %w", err)
	}

	writing.Paragraph = paragraph

	// Get segments
	rows, err := db.conn.Query(`
		SELECT segment_text
		FROM ielts_writing_segments
		WHERE ielts_writing_id = $1
		ORDER BY segment_order
	`, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get segments: %w", err)
	}
	defer rows.Close()

	writing.Segment = []string{}
	for rows.Next() {
		var segment string
		if err := rows.Scan(&segment); err != nil {
			return nil, fmt.Errorf("failed to scan segment: %w", err)
		}
		writing.Segment = append(writing.Segment, segment)
	}

	// Vocabs are now fetched separately via /api/v1/ielts/writings/vocab endpoint
	writing.Vocabs = []models.APIVocabularyResponse{}

	return &writing, nil
}
