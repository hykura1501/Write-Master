package database

import (
	"fmt"

	"english-datpmt-api/internal/models"
)

// GetWritingVocabs retrieves vocabularies for a writing by ID
func (db *DB) GetWritingVocabs(writingID int) ([]models.APIVocabularyResponse, error) {
	vocabRows, err := db.conn.Query(`
		SELECT v.id, v.keyword, v.type, v.meaning, v.pronunciation, v.example
		FROM vocabularies v
		INNER JOIN writing_vocabs wv ON v.id = wv.vocab_id
		WHERE wv.writing_id = $1
		ORDER BY v.id
	`, writingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get vocabularies: %w", err)
	}
	defer vocabRows.Close()

	vocabs := []models.APIVocabularyResponse{}
	for vocabRows.Next() {
		var vocab models.APIVocabularyResponse
		var meaning, pronunciation string

		if err := vocabRows.Scan(
			&vocab.ID,
			&vocab.Keyword,
			&vocab.Type,
			&meaning,
			&pronunciation,
			&vocab.Example,
		); err != nil {
			return nil, fmt.Errorf("failed to scan vocabulary: %w", err)
		}

		vocab.Details = models.VocabularyDetails{
			Meaning:       meaning,
			Pronunciation: pronunciation,
		}

		vocabs = append(vocabs, vocab)
	}

	return vocabs, nil
}

// GetIELTSWritingVocabs retrieves vocabularies for an IELTS writing by ID
func (db *DB) GetIELTSWritingVocabs(writingID int) ([]models.APIVocabularyResponse, error) {
	vocabRows, err := db.conn.Query(`
		SELECT v.id, v.keyword, v.type, v.meaning, v.pronunciation, v.example, v.status
		FROM vocabularies v
		INNER JOIN ielts_writing_vocabs iwv ON v.id = iwv.vocab_id
		WHERE iwv.ielts_writing_id = $1
		ORDER BY v.id
	`, writingID)
	if err != nil {
		return nil, fmt.Errorf("failed to get vocabularies: %w", err)
	}
	defer vocabRows.Close()

	vocabs := []models.APIVocabularyResponse{}
	for vocabRows.Next() {
		var vocab models.APIVocabularyResponse
		var meaning, pronunciation string

		if err := vocabRows.Scan(
			&vocab.ID,
			&vocab.Keyword,
			&vocab.Type,
			&meaning,
			&pronunciation,
			&vocab.Example,
		); err != nil {
			return nil, fmt.Errorf("failed to scan vocabulary: %w", err)
		}

		vocab.Details = models.VocabularyDetails{
			Meaning:       meaning,
			Pronunciation: pronunciation,
		}

		vocabs = append(vocabs, vocab)
	}

	return vocabs, nil
}
