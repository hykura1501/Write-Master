package database

import (
	"database/sql"
	"fmt"
	"log"

	"english-datpmt-crawler/internal/models"
)

// SaveWriting saves a writing exercise to the database
func (db *DB) SaveWriting(writing *models.Writing) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Upsert writing
	query := `
		INSERT INTO writings (id, title, paragraph, category_id, level_id, type_id, status, attempt_count, updated_at, crawled_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			paragraph = EXCLUDED.paragraph,
			category_id = EXCLUDED.category_id,
			level_id = EXCLUDED.level_id,
			type_id = EXCLUDED.type_id,
			status = EXCLUDED.status,
			attempt_count = EXCLUDED.attempt_count,
			updated_at = NOW(),
			crawled_at = NOW()
	`
	_, err = tx.Exec(query,
		writing.ID,
		writing.Title,
		writing.Paragraph,
		writing.CategoryID,
		writing.LevelID,
		writing.TypeID,
		writing.Status,
		writing.AttemptCount,
	)
	if err != nil {
		return fmt.Errorf("failed to save writing: %w", err)
	}

	// Delete old segments
	_, err = tx.Exec("DELETE FROM writing_segments WHERE writing_id = $1", writing.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old segments: %w", err)
	}

	// Insert segments
	for i, segment := range writing.Segments {
		_, err = tx.Exec(
			"INSERT INTO writing_segments (writing_id, segment_text, segment_order) VALUES ($1, $2, $3)",
			writing.ID, segment, i+1,
		)
		if err != nil {
			return fmt.Errorf("failed to insert segment: %w", err)
		}
	}

	// Save vocabularies and create relationships
	for _, vocab := range writing.Vocabs {
		vocabID, err := db.saveVocabulary(tx, &vocab)
		if err != nil {
			return fmt.Errorf("failed to save vocabulary: %w", err)
		}

		// Create writing-vocab relationship
		_, err = tx.Exec(
			`INSERT INTO writing_vocabs (writing_id, vocab_id)
			 VALUES ($1, $2)
			 ON CONFLICT (writing_id, vocab_id) DO NOTHING`,
			writing.ID, vocabID,
		)
		if err != nil {
			return fmt.Errorf("failed to create writing-vocab relationship: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Saved writing ID: %d", writing.ID)
	return nil
}

// SaveIELTSWriting saves an IELTS writing exercise to the database
func (db *DB) SaveIELTSWriting(writing *models.IELTSWriting) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Upsert IELTS writing
	query := `
		INSERT INTO ielts_writings (id, title, paragraph, category_id, level_id, type_id, updated_at, crawled_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			paragraph = EXCLUDED.paragraph,
			category_id = EXCLUDED.category_id,
			level_id = EXCLUDED.level_id,
			type_id = EXCLUDED.type_id,
			updated_at = NOW(),
			crawled_at = NOW()
	`
	_, err = tx.Exec(query,
		writing.ID,
		writing.Title,
		writing.Paragraph,
		writing.CategoryID,
		writing.LevelID,
		writing.TypeID,
	)
	if err != nil {
		return fmt.Errorf("failed to save IELTS writing: %w", err)
	}

	// Delete old segments
	_, err = tx.Exec("DELETE FROM ielts_writing_segments WHERE ielts_writing_id = $1", writing.ID)
	if err != nil {
		return fmt.Errorf("failed to delete old segments: %w", err)
	}

	// Insert segments
	for i, segment := range writing.Segments {
		_, err = tx.Exec(
			"INSERT INTO ielts_writing_segments (ielts_writing_id, segment_text, segment_order) VALUES ($1, $2, $3)",
			writing.ID, segment, i+1,
		)
		if err != nil {
			return fmt.Errorf("failed to insert segment: %w", err)
		}
	}

	// Save vocabularies and create relationships
	for _, vocab := range writing.Vocabs {
		vocabID, err := db.saveVocabulary(tx, &vocab)
		if err != nil {
			return fmt.Errorf("failed to save vocabulary: %w", err)
		}

		// Create IELTS writing-vocab relationship
		_, err = tx.Exec(
			`INSERT INTO ielts_writing_vocabs (ielts_writing_id, vocab_id)
			 VALUES ($1, $2)
			 ON CONFLICT (ielts_writing_id, vocab_id) DO NOTHING`,
			writing.ID, vocabID,
		)
		if err != nil {
			return fmt.Errorf("failed to create IELTS writing-vocab relationship: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Saved IELTS writing ID: %d", writing.ID)
	return nil
}

// saveVocabulary saves a vocabulary item and returns its ID
func (db *DB) saveVocabulary(tx *sql.Tx, vocab *models.Vocabulary) (int, error) {
	var vocabID int

	// Try to find existing vocabulary by keyword and type
	err := tx.QueryRow(
		"SELECT id FROM vocabularies WHERE keyword = $1 AND type = $2",
		vocab.Keyword, vocab.Type,
	).Scan(&vocabID)

	if err == sql.ErrNoRows {
		// Insert new vocabulary
		err = tx.QueryRow(
			`INSERT INTO vocabularies (id, keyword, type, meaning, pronunciation, example)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 ON CONFLICT (id) DO UPDATE SET
				keyword = EXCLUDED.keyword,
				type = EXCLUDED.type,
				meaning = EXCLUDED.meaning,
				pronunciation = EXCLUDED.pronunciation,
				example = EXCLUDED.example,
				updated_at = NOW()
			 RETURNING id`,
			vocab.ID, vocab.Keyword, vocab.Type, vocab.Meaning, vocab.Pronunciation, vocab.Example,
		).Scan(&vocabID)
		if err != nil {
			return 0, fmt.Errorf("failed to insert vocabulary: %w", err)
		}
	} else if err != nil {
		return 0, fmt.Errorf("failed to query vocabulary: %w", err)
	}

	return vocabID, nil
}

// GetCategoryIDByName gets category ID by name
func (db *DB) GetCategoryIDByName(name string) (*int, error) {
	var id int
	err := db.conn.QueryRow("SELECT id FROM categories WHERE name = $1", name).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get category ID: %w", err)
	}
	return &id, nil
}

// GetCategoryIDBySlug gets category ID by slug
func (db *DB) GetCategoryIDBySlug(slug string) (*int, error) {
	var id int
	err := db.conn.QueryRow("SELECT id FROM categories WHERE slug = $1", slug).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get category ID by slug: %w", err)
	}
	return &id, nil
}

// GetLevelIDBySlug gets level ID by slug
func (db *DB) GetLevelIDBySlug(slug string) (*int, error) {
	var id int
	err := db.conn.QueryRow("SELECT id FROM levels WHERE slug = $1", slug).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get level ID: %w", err)
	}
	return &id, nil
}

// GetWritingTypeIDBySlug gets writing type ID by slug
func (db *DB) GetWritingTypeIDBySlug(slug string) (*int, error) {
	var id int
	err := db.conn.QueryRow("SELECT id FROM writing_types WHERE slug = $1", slug).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get writing type ID: %w", err)
	}
	return &id, nil
}
