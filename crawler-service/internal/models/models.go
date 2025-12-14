package models

import "time"

// Category represents a content category
type Category struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Slug        string    `json:"slug" db:"slug"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Level represents a difficulty level
type Level struct {
	ID         int       `json:"id" db:"id"`
	Name       string    `json:"name" db:"name"`
	Slug       string    `json:"slug" db:"slug"`
	OrderIndex int       `json:"order_index" db:"order_index"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// WritingType represents a type of writing exercise
type WritingType struct {
	ID        int       `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	Slug      string    `json:"slug" db:"slug"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Writing represents a writing exercise
type Writing struct {
	ID           int       `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Paragraph    string    `json:"paragraph" db:"paragraph"`
	CategoryID   *int      `json:"category_id" db:"category_id"`
	LevelID      *int      `json:"level_id" db:"level_id"`
	TypeID       *int      `json:"type_id" db:"type_id"`
	Status       string    `json:"status" db:"status"`
	AttemptCount int       `json:"attempt_count" db:"attempt_count"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	CrawledAt    time.Time `json:"crawled_at" db:"crawled_at"`

	// Related data
	Vocabs   []Vocabulary `json:"vocabs,omitempty"`
	Segments []string     `json:"segments,omitempty"`
}

// IELTSWriting represents an IELTS writing exercise
type IELTSWriting struct {
	ID         int       `json:"id" db:"id"`
	Title      string    `json:"title" db:"title"`
	Paragraph  string    `json:"paragraph" db:"paragraph"`
	CategoryID *int      `json:"category_id" db:"category_id"`
	LevelID    *int      `json:"level_id" db:"level_id"`
	TypeID     *int      `json:"type_id" db:"type_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
	CrawledAt  time.Time `json:"crawled_at" db:"crawled_at"`

	// Related data
	Vocabs   []Vocabulary `json:"vocabs,omitempty"`
	Segments []string     `json:"segments,omitempty"`
}

// Sentence represents a sentence exercise
type Sentence struct {
	ID         int       `json:"id" db:"id"`
	Text       string    `json:"text" db:"text"`
	CategoryID *int      `json:"category_id" db:"category_id"`
	LevelID    *int      `json:"level_id" db:"level_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
	CrawledAt  time.Time `json:"crawled_at" db:"crawled_at"`
}

// Vocabulary represents a vocabulary item
type Vocabulary struct {
	ID            int    `json:"id" db:"id"`
	Keyword       string `json:"keyword" db:"keyword"`
	Type          string `json:"type" db:"type"`
	Meaning       string `json:"meaning" db:"meaning"`
	Pronunciation string `json:"pronunciation" db:"pronunciation"`
	Example       string `json:"example" db:"example"`
	Status        string `json:"status" db:"status"`
}

// VocabularyDetails represents vocabulary details from API (nested in details object)
type VocabularyDetails struct {
	Meaning       string `json:"meaning"`
	Pronunciation string `json:"pronunciation"`
}

// APIVocabularyResponse represents vocabulary item from API response (with nested details)
type APIVocabularyResponse struct {
	ID      int               `json:"id"`
	Keyword string            `json:"keyword"`
	Type    string            `json:"type"`
	Details VocabularyDetails `json:"details"`
	Example string            `json:"example"`
	Status  *string           `json:"status"` // Can be null
}

// ToVocabulary converts APIVocabularyResponse to Vocabulary model
func (av *APIVocabularyResponse) ToVocabulary() Vocabulary {
	status := ""
	if av.Status != nil {
		status = *av.Status
	}
	return Vocabulary{
		ID:            av.ID,
		Keyword:       av.Keyword,
		Type:          av.Type,
		Meaning:       av.Details.Meaning,
		Pronunciation: av.Details.Pronunciation,
		Example:       av.Example,
		Status:        status,
	}
}

// APIWritingResponse represents the API response for writing detail
type APIWritingResponse struct {
	ID        int                     `json:"id"`
	Title     string                  `json:"title"`
	Paragraph string                  `json:"paragraph"`
	Vocabs    []APIVocabularyResponse `json:"vocabs"`
	Segment   []string                `json:"segment"`
}

// APISentenceResponse represents the API response for sentence
type APISentenceResponse struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// WritingListItem represents an item from the list page
type WritingListItem struct {
	ID        int
	Title     string
	Category  string
	Level     string
	Type      string
	Status    string
	DetailURL string
}
