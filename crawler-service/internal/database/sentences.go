package database

import (
	"fmt"
	"log"

	"english-datpmt-crawler/internal/models"
)

// SaveSentence saves a sentence to the database
func (db *DB) SaveSentence(sentence *models.Sentence) error {
	query := `
		INSERT INTO sentences (id, text, category_id, level_id, updated_at, crawled_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			text = EXCLUDED.text,
			category_id = EXCLUDED.category_id,
			level_id = EXCLUDED.level_id,
			updated_at = NOW(),
			crawled_at = NOW()
	`
	_, err := db.conn.Exec(query,
		sentence.ID,
		sentence.Text,
		sentence.CategoryID,
		sentence.LevelID,
	)
	if err != nil {
		return fmt.Errorf("failed to save sentence: %w", err)
	}

	log.Printf("Saved sentence ID: %d", sentence.ID)
	return nil
}

// SaveSentencesBatch saves multiple sentences in a batch
func (db *DB) SaveSentencesBatch(sentences []*models.Sentence) error {
	if len(sentences) == 0 {
		return nil
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO sentences (id, text, category_id, level_id, updated_at, crawled_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		ON CONFLICT (id) DO UPDATE SET
			text = EXCLUDED.text,
			category_id = EXCLUDED.category_id,
			level_id = EXCLUDED.level_id,
			updated_at = NOW(),
			crawled_at = NOW()
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, sentence := range sentences {
		_, err = stmt.Exec(
			sentence.ID,
			sentence.Text,
			sentence.CategoryID,
			sentence.LevelID,
		)
		if err != nil {
			return fmt.Errorf("failed to insert sentence: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Printf("Saved %d sentences in batch", len(sentences))
	return nil
}

