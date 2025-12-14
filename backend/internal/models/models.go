package models

// APIWritingResponse represents the API response for writing detail
type APIWritingResponse struct {
	ID        int                     `json:"id"`
	Title     string                  `json:"title"`
	Paragraph string                  `json:"paragraph"`
	Vocabs    []APIVocabularyResponse `json:"vocabs"`
	Segment   []string                `json:"segment"`
}

// APIIELTSWritingResponse represents the API response for IELTS writing detail
type APIIELTSWritingResponse struct {
	ID        int                     `json:"id"`
	Title     string                  `json:"title"`
	Paragraph string                  `json:"paragraph"`
	Vocabs    []APIVocabularyResponse `json:"vocabs"`
	Segment   []string                `json:"segment"`
}

// APIVocabularyResponse represents vocabulary item in API response (with nested details)
type APIVocabularyResponse struct {
	ID      int               `json:"id"`
	Keyword string            `json:"keyword"`
	Type    string            `json:"type"`
	Details VocabularyDetails `json:"details"`
	Example string            `json:"example"`
	Status  *string           `json:"status,omitempty"`
}

// VocabularyDetails represents vocabulary details nested in details object
type VocabularyDetails struct {
	Meaning       string `json:"meaning"`
	Pronunciation string `json:"pronunciation"`
}

// APISentenceResponse represents the API response for sentence
type APISentenceResponse struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}
