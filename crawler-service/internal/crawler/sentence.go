package crawler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"english-datpmt-crawler/internal/database"
	"english-datpmt-crawler/internal/models"
)

// SentenceCrawler handles crawling of sentence exercises
type SentenceCrawler struct {
	db            *database.DB
	baseURL       string
	sessionCookie string // Session cookie for API requests
}

// NewSentenceCrawler creates a new sentence crawler
func NewSentenceCrawler(db *database.DB, baseURL string) *SentenceCrawler {
	return &SentenceCrawler{
		db:            db,
		baseURL:       baseURL,
		sessionCookie: getSessionCookieFromEnv(),
	}
}

// SentenceResponse represents a single sentence response from API
type SentenceResponse struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

// fetchNextSentence fetches the next sentence using the pagination API
func (sc *SentenceCrawler) fetchNextSentence(apiURL string, level string, categoryID int, sentenceIDs []int) (*SentenceResponse, error) {
	// Build form data: level, category, and sentence_ids[]
	formValues := []string{
		fmt.Sprintf("level=%s", level),
		fmt.Sprintf("category=%d", categoryID),
	}

	// Add sentence_ids[] parameters
	for _, id := range sentenceIDs {
		formValues = append(formValues, fmt.Sprintf("sentence_ids[]=%d", id))
	}

	formData := strings.NewReader(strings.Join(formValues, "&"))

	// Create HTTP POST request with form data
	req, err := http.NewRequest("POST", apiURL, formData)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	// Add cookie to request
	if sc.sessionCookie != "" {
		req.Header.Set("Cookie", sc.sessionCookie)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Accept-Language", "en,vi-VN;q=0.9,vi;q=0.8")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{
		Timeout: 30 * time.Second,
		// Disable redirect following to catch sign_in redirects
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return fmt.Errorf("stopped after 10 redirects")
			}
			location := req.URL.String()
			if strings.Contains(location, "/users/sign_in") {
				return fmt.Errorf("redirected to sign_in - cookie may be expired")
			}
			return nil
		},
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error fetching API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Check if redirected to sign in
		if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
			location := resp.Header.Get("Location")
			if strings.Contains(location, "/users/sign_in") {
				return nil, fmt.Errorf("API redirected to sign_in - cookie may be expired (status %d)", resp.StatusCode)
			}
		}
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var sentence SentenceResponse
	if err := json.NewDecoder(resp.Body).Decode(&sentence); err != nil {
		return nil, fmt.Errorf("error decoding API response: %w", err)
	}

	return &sentence, nil
}

// Crawl fetches sentences from API for given level and category
// category can be either categoryID (int) or categorySlug (string)
func (sc *SentenceCrawler) Crawl(level string, category interface{}) error {
	var categoryID *int

	switch v := category.(type) {
	case int:
		// Use category ID directly
		categoryID = &v
	case string:
		// Use category slug - need to get ID from database
		catID, err := sc.db.GetCategoryIDBySlug(v)
		if err != nil || catID == nil {
			return fmt.Errorf("category slug not found: %s", v)
		}
		categoryID = catID
	default:
		return fmt.Errorf("invalid category type, expected int or string")
	}

	apiURL := fmt.Sprintf("%s/api/v2/sentences", sc.baseURL)
	log.Printf("Fetching sentences from API: %s (level=%s, category=%d)", apiURL, level, *categoryID)

	// Start with sentence_ids[]=-1 to get the first sentence
	sentenceIDs := []int{-1}
	allSentences := make([]*models.Sentence, 0)
	levelID, _ := sc.db.GetLevelIDBySlug(level)

	// Keep fetching until no more sentences
	for {
		sentence, err := sc.fetchNextSentence(apiURL, level, *categoryID, sentenceIDs)
		if err != nil {
			return fmt.Errorf("error fetching sentence: %w", err)
		}

		// If no ID returned, we've reached the end
		if sentence.ID == 0 {
			break
		}

		// Save the sentence
		sentenceModel := &models.Sentence{
			ID:         sentence.ID,
			Text:       sentence.Text,
			CategoryID: categoryID,
			LevelID:    levelID,
		}
		allSentences = append(allSentences, sentenceModel)

		// Update sentence_ids for next request: always include -1 and the current sentence ID
		sentenceIDs = []int{-1, sentence.ID}

		// Log progress every 100 sentences
		if len(allSentences)%100 == 0 {
			log.Printf("Fetched %d sentences so far...", len(allSentences))
		}
	}

	log.Printf("Fetched %d sentences from API for level=%s, category=%d", len(allSentences), level, *categoryID)

	// Save in batch
	if err := sc.db.SaveSentencesBatch(allSentences); err != nil {
		return fmt.Errorf("error saving sentences: %w", err)
	}

	return nil
}

// CrawlAll crawls all sentences for all levels and categories
// Uses category slugs from database
func (sc *SentenceCrawler) CrawlAll() error {
	levels := []string{"beginner", "intermediate", "advanced"}

	// Category slugs from website
	categorySlugs := []string{
		"personal-communication",
		"everyday-life",
		"transportation-travel",
		"school-education",
		"work-business",
		"public-services",
		"health-medicine",
		"shopping-money",
		"food-drink",
		"entertainment-leisure",
		"nature-environment",
		"science-technology",
		"culture-society",
		"government-politics",
		"history-geography",
		"sports-fitness",
		"arts-literature",
		"religion-spirituality",
		"law-justice",
		"philosophy-ethics",
	}

	for _, categorySlug := range categorySlugs {
		for _, level := range levels {
			if err := sc.Crawl(level, categorySlug); err != nil {
				log.Printf("Error crawling sentences for level=%s, category=%s: %v", level, categorySlug, err)
				// Continue with next combination
				continue
			}
		}
	}

	return nil
}

// GetCategoryIDFromName maps category name to ID
func (sc *SentenceCrawler) GetCategoryIDFromName(name string) (int, error) {
	// Map category names to IDs (0-19)
	categoryMap := map[string]int{
		"Personal & Communication": 0,
		"Everyday Life":            1,
		"Transportation & Travel":  2,
		"School & Education":       3,
		"Work & Business":          4,
		"Public Services":          5,
		"Health & Medicine":        6,
		"Shopping & Money":         7,
		"Food & Drink":             8,
		"Entertainment & Leisure":  9,
		"Nature & Environment":     10,
		"Science & Technology":     11,
		"Culture & Society":        12,
		"Government & Politics":    13,
		"History & Geography":      14,
		"Sports & Fitness":         15,
		"Arts & Literature":        16,
		"Religion & Spirituality":  17,
		"Law & Justice":            18,
		"Philosophy & Ethics":      19,
	}

	// Try exact match first
	if id, ok := categoryMap[name]; ok {
		return id, nil
	}

	// Try partial match
	for catName, id := range categoryMap {
		if strings.Contains(name, catName) || strings.Contains(catName, name) {
			return id, nil
		}
	}

	return 0, fmt.Errorf("category not found: %s", name)
}
