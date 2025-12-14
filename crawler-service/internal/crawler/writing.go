package crawler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"english-datpmt-crawler/internal/database"
	"english-datpmt-crawler/internal/models"

	"github.com/gocolly/colly/v2"
)

const baseURL = "https://english.datpmt.com"

// WritingMetadata stores metadata for a writing item
type WritingMetadata struct {
	Level    string
	Type     string
	Category string
	Status   string
	IsIELTS  bool
}

// WritingItem represents an item to be processed
type WritingItem struct {
	ID       int
	IsIELTS  bool
	Metadata *WritingMetadata
}

// WritingCrawler handles crawling of writing exercises
type WritingCrawler struct {
	db            *database.DB
	collector     *colly.Collector
	baseURL       string
	metadata      map[int]*WritingMetadata // Store metadata by ID
	sessionCookie string                   // Session cookie for API requests
	totalPages    map[string]int           // Track total pages per list URL
	pagesMutex    sync.Mutex               // Mutex to protect totalPages map
	metadataMutex sync.Mutex               // Mutex to protect metadata map
	itemQueue     chan WritingItem         // Channel for items to process
	workerCount   int                      // Number of worker goroutines
	wg            sync.WaitGroup           // WaitGroup for workers
	errorFile     *os.File                 // File to log errors
	errorMutex    sync.Mutex               // Mutex to protect error file writes
}

// NewWritingCrawler creates a new writing crawler
func NewWritingCrawler(db *database.DB, baseURL string) *WritingCrawler {
	c := colly.NewCollector(
		colly.AllowedDomains("english.datpmt.com"),
		colly.Async(true),
	)

	// Set rate limiting
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*",
		Parallelism: 2,
		Delay:       1 * 1000000000, // 1 second
	})

	// Set timeout
	c.SetRequestTimeout(30 * time.Second)

	// Add cookie to all requests
	sessionCookie := getSessionCookieFromEnv()
	c.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Cookie", sessionCookie)
		r.Headers.Set("Accept", "*/*")
		r.Headers.Set("Accept-Language", "en,vi-VN;q=0.9,vi;q=0.8")
		r.Headers.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")
	})

	// Open error log file (append mode)
	errorFile, err := os.OpenFile("crawl_errors.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Printf("Warning: Failed to open error log file: %v", err)
		errorFile = nil
	}

	crawler := &WritingCrawler{
		db:            db,
		collector:     c,
		baseURL:       baseURL,
		metadata:      make(map[int]*WritingMetadata),
		sessionCookie: sessionCookie,
		totalPages:    make(map[string]int),
		pagesMutex:    sync.Mutex{},
		metadataMutex: sync.Mutex{},
		itemQueue:     make(chan WritingItem, 5000), // Buffer for 100 items
		workerCount:   20,                           // 10 worker goroutines
		errorFile:     errorFile,
		errorMutex:    sync.Mutex{},
	}

	crawler.setupCollector()
	crawler.startWorkers()
	return crawler
}

// logError logs error to file
func (wc *WritingCrawler) logError(id int, isIELTS bool, errMsg string) {
	if wc.errorFile == nil {
		return
	}

	wc.errorMutex.Lock()
	defer wc.errorMutex.Unlock()

	itemType := "Writing"
	if isIELTS {
		itemType = "IELTS Writing"
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	errorLine := fmt.Sprintf("[%s] %s ID=%d: %s\n", timestamp, itemType, id, errMsg)

	if _, err := wc.errorFile.WriteString(errorLine); err != nil {
		log.Printf("Failed to write error to file: %v", err)
	}

	// Flush to ensure it's written immediately
	wc.errorFile.Sync()
}

// startWorkers starts worker goroutines to process items
func (wc *WritingCrawler) startWorkers() {
	for i := 0; i < wc.workerCount; i++ {
		wc.wg.Add(1)
		go wc.worker(i)
	}
}

// worker processes items from the queue
func (wc *WritingCrawler) worker(id int) {
	defer wc.wg.Done()

	for item := range wc.itemQueue {
		log.Printf("Worker %d: Processing writing ID %d (IELTS: %v)", id, item.ID, item.IsIELTS)

		// Fetch and save the writing
		if err := wc.fetchAndSaveWriting(item.ID, item.IsIELTS, item.Metadata); err != nil {
			wc.logError(item.ID, item.IsIELTS, err.Error())
		}
	}
}

// getSessionCookie returns the session cookie for API requests
func (wc *WritingCrawler) getSessionCookie() string {
	if wc.sessionCookie != "" {
		return wc.sessionCookie
	}
	return getSessionCookieFromEnv()
}

func (wc *WritingCrawler) setupCollector() {
	// IMPORTANT: Register pagination handler FIRST to ensure it's ready when first page loads
	// Extract total items and calculate total pages, then generate all page URLs
	wc.collector.OnHTML("span.pagy-info", func(e *colly.HTMLElement) {
		// Get text content (handles nested <b> tags)
		text := strings.TrimSpace(e.DOM.Text())
		log.Printf("🔍 DEBUG: Found pagy-info text: '%s' (URL: %s)", text, e.Request.URL.String())

		// Extract total items from text like "Displaying items 1-6 of 652 in total"
		// Also handle format with <b> tags: "Displaying items 1-6 of 652 in total"
		re := regexp.MustCompile(`of\s+(\d+)\s+in\s+total`)
		matches := re.FindStringSubmatch(text)
		if len(matches) > 1 {
			totalItems, err := strconv.Atoi(matches[1])
			if err == nil && totalItems > 0 {
				// Calculate total pages (assuming 6 items per page based on HTML)
				itemsPerPage := 6
				totalPages := (totalItems + itemsPerPage - 1) / itemsPerPage // Ceiling division

				log.Printf("📊 Found total items: %d, calculated total pages: %d", totalItems, totalPages)

				// Get base URL
				currentURL := e.Request.URL
				basePath := currentURL.Path
				query := currentURL.Query()
				query.Del("page") // Remove page parameter if exists

				baseQuery := ""
				if len(query) > 0 {
					baseQuery = "?" + query.Encode()
				}

				key := basePath + baseQuery
				log.Printf("🔑 DEBUG: Generated key for pagination: '%s' (from URL: %s)", key, currentURL.String())

				// Only generate pages if we haven't done it for this list yet (thread-safe)
				wc.pagesMutex.Lock()
				alreadyGenerated := wc.totalPages[key] > 0
				if !alreadyGenerated {
					wc.totalPages[key] = totalPages
					log.Printf("💾 DEBUG: Stored totalPages['%s'] = %d", key, totalPages)
				} else {
					log.Printf("⚠️  DEBUG: Key '%s' already exists with value %d - SKIPPING generation", key, wc.totalPages[key])
				}
				wc.pagesMutex.Unlock()

				if !alreadyGenerated {
					// Generate URLs for all pages
					log.Printf("🚀 Generating URLs for ALL %d pages of '%s'", totalPages, key)
					queuedCount := 0
					for page := 1; page <= totalPages; page++ {
						var pageURL string
						if baseQuery != "" {
							pageURL = fmt.Sprintf("%s%s%s&page=%d", wc.baseURL, basePath, baseQuery, page)
						} else {
							pageURL = fmt.Sprintf("%s%s?page=%d", wc.baseURL, basePath, page)
						}

						// Queue the page URL using collector directly to avoid issues
						if err := wc.collector.Visit(pageURL); err == nil {
							queuedCount++
							if page <= 5 || page%20 == 0 || page == totalPages {
								log.Printf("  ✓ Queued page %d/%d: %s", page, totalPages, pageURL)
							}
						} else {
							log.Printf("  ✗ Failed to queue page %d: %v", page, err)
						}
					}
					log.Printf("✅ Finished queueing %d/%d pages for '%s'", queuedCount, totalPages, key)
				} else {
					log.Printf("ℹ️  Pages for '%s' already generated (total: %d) - skipping", key, wc.totalPages[key])
				}
			} else {
				log.Printf("❌ DEBUG: Failed to parse totalItems from: '%s' (error: %v)", text, err)
			}
		} else {
			log.Printf("❌ DEBUG: No match found in pagy-info text: '%s'", text)
		}
	})

	// Extract writing items from list pages
	wc.collector.OnHTML("#exercise-grid .col-md-6", func(e *colly.HTMLElement) {
		item := wc.extractWritingItem(e, e.Request.URL.Path)
		if item.ID > 0 {
			isIELTS := strings.Contains(e.Request.URL.Path, "/ielts/")

			// Create metadata
			metadata := &WritingMetadata{
				Level:    item.Level,
				Type:     item.Type,
				Category: item.Category,
				Status:   item.Status,
				IsIELTS:  isIELTS,
			}

			// Store metadata (for reference)
			wc.metadataMutex.Lock()
			wc.metadata[item.ID] = metadata
			wc.metadataMutex.Unlock()

			// Queue item for immediate processing by worker (fetch API and save)
			writingItem := WritingItem{
				ID:       item.ID,
				IsIELTS:  isIELTS,
				Metadata: metadata,
			}

			select {
			case wc.itemQueue <- writingItem:
				// Successfully queued
			default:
				log.Printf("Warning: Queue full, dropping item ID %d", item.ID)
			}
		}
	})

	// Track visited URLs to avoid duplicates (using collector's visited map)
	// Extract pagination links - comprehensive approach
	// Note: This handler is kept as backup, main pagination is handled by pagy-info handler
	wc.collector.OnHTML("nav.pagination a.page-pagy", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		if href != "" && !strings.Contains(href, "javascript:void(0)") {
			var fullURL string
			if strings.HasPrefix(href, "/") {
				fullURL = wc.baseURL + href
			} else if strings.HasPrefix(href, "http") {
				fullURL = href
			} else {
				return
			}

			log.Printf("DEBUG: Found pagination link: %s", fullURL)
			// Don't queue here, let pagy-info handler do it to avoid duplicates
		}
	})

	// Also check for next/prev links
	wc.collector.OnHTML("nav.pagination a[rel='next']", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		if href != "" && !strings.Contains(href, "javascript:void(0)") {
			var fullURL string
			if strings.HasPrefix(href, "/") {
				fullURL = wc.baseURL + href
			} else if strings.HasPrefix(href, "http") {
				fullURL = href
			} else {
				return
			}

			log.Printf("Queueing next page: %s", fullURL)
			e.Request.Visit(fullURL)
		}
	})

	// Also extract max page from pagination links as backup
	wc.collector.OnHTML("nav.pagination a.page-pagy", func(e *colly.HTMLElement) {
		href := e.Attr("href")
		text := strings.TrimSpace(e.Text)

		// Get current URL to build base path
		currentURL := e.Request.URL
		basePath := currentURL.Path
		query := currentURL.Query()
		query.Del("page")

		baseQuery := ""
		if len(query) > 0 {
			baseQuery = "?" + query.Encode()
		}

		key := basePath + baseQuery
		maxPage := 0

		// Extract page number from href
		if href != "" && !strings.Contains(href, "javascript:void(0)") {
			re := regexp.MustCompile(`page=(\d+)`)
			matches := re.FindStringSubmatch(href)
			if len(matches) > 1 {
				if pageNum, err := strconv.Atoi(matches[1]); err == nil {
					if pageNum > maxPage {
						maxPage = pageNum
					}
				}
			}
		}

		// Also check page number from text
		if text != "" {
			if pageNum, err := strconv.Atoi(text); err == nil {
				if pageNum > maxPage {
					maxPage = pageNum
				}
			}
		}

		// If we found a high page number and haven't generated pages yet, generate them (thread-safe)
		if maxPage > 0 {
			wc.pagesMutex.Lock()
			currentMax := wc.totalPages[key]
			alreadyGenerated := currentMax > 0
			if !alreadyGenerated && maxPage > currentMax {
				wc.totalPages[key] = maxPage
			}
			wc.pagesMutex.Unlock()

			if !alreadyGenerated && maxPage > currentMax {
				log.Printf("🚀 Found max page %d from pagination, generating ALL pages for %s", maxPage, key)
				queuedCount := 0
				for page := 1; page <= maxPage; page++ {
					var pageURL string
					if baseQuery != "" {
						pageURL = fmt.Sprintf("%s%s%s&page=%d", wc.baseURL, basePath, baseQuery, page)
					} else {
						pageURL = fmt.Sprintf("%s%s?page=%d", wc.baseURL, basePath, page)
					}

					if err := e.Request.Visit(pageURL); err == nil {
						queuedCount++
						if page%20 == 0 || page == 1 || page == maxPage {
							log.Printf("  ✓ Queued page %d/%d", page, maxPage)
						}
					} else {
						log.Printf("  ✗ Failed to queue page %d: %v", page, err)
					}
				}
				log.Printf("✅ Finished queueing %d/%d pages for %s", queuedCount, maxPage, key)
			}
		}
	})

	// Note: Total items extraction is handled above in the main pagy-info handler

	// Note: We no longer need to handle detail pages since we fetch API directly from list items

	wc.collector.OnError(func(r *colly.Response, err error) {
		errMsg := fmt.Sprintf("Error crawling %s: %v", r.Request.URL, err)
		log.Printf(errMsg)

		// Log to file
		if r != nil && r.Request != nil {
			wc.logError(0, strings.Contains(r.Request.URL.Path, "/ielts/"), errMsg)
		}
	})
}

// extractWritingItem extracts writing item information from list page HTML
func (wc *WritingCrawler) extractWritingItem(e *colly.HTMLElement, currentURL string) models.WritingListItem {
	item := models.WritingListItem{}

	// Extract title
	title := e.DOM.Find("h3.h5").Text()
	item.Title = strings.TrimSpace(title)

	// Extract ID from detail link (check both /writing/ and /ielts/)
	detailLink := e.DOM.Find("a[href*='/writing/'], a[href*='/ielts/']").First()
	if detailLink.Length() > 0 {
		href, _ := detailLink.Attr("href")
		item.DetailURL = href

		// Extract ID from URL (handle both /writing/ID and /ielts/writing/ID)
		re := regexp.MustCompile(`/(?:ielts/)?(?:writing/)?(\d+)`)
		matches := re.FindStringSubmatch(href)
		if len(matches) > 1 {
			if id, err := strconv.Atoi(matches[1]); err == nil {
				item.ID = id
			}
		}
	}

	// Extract category from text
	categoryText := e.DOM.Find(".text-gray-500").Last().Text()
	item.Category = strings.TrimSpace(strings.TrimPrefix(categoryText, "| "))

	// Extract status
	statusSpan := e.DOM.Find("span[class*='bg-']").First()
	if statusSpan.Length() > 0 {
		item.Status = strings.TrimSpace(statusSpan.Text())
	}

	// Extract level and type from URL path
	// URL format: /writing/{level}/{type} or /ielts/{level}/{type}
	parts := strings.Split(strings.Trim(currentURL, "/"), "/")
	if len(parts) >= 3 {
		// Skip first part if it's "writing" or "ielts"
		startIdx := 0
		if parts[0] == "writing" || parts[0] == "ielts" {
			startIdx = 1
		}
		if len(parts) > startIdx+1 {
			item.Level = parts[startIdx]
			item.Type = parts[startIdx+1]
		}
	}

	return item
}

// fetchAndSaveWriting fetches writing detail from API and saves to database
func (wc *WritingCrawler) fetchAndSaveWriting(id int, isIELTS bool, metadata *WritingMetadata) error {
	if metadata == nil {
		// Try to get from stored metadata
		wc.metadataMutex.Lock()
		metadata = wc.metadata[id]
		wc.metadataMutex.Unlock()

		if metadata == nil {
			metadata = &WritingMetadata{IsIELTS: isIELTS}
		}
	}

	return wc.fetchWritingDetail(id, isIELTS, metadata)
}

// fetchWritingDetail fetches writing detail from API
func (wc *WritingCrawler) fetchWritingDetail(id int, isIELTS bool, metadata *WritingMetadata) error {
	var apiURL string
	if isIELTS {
		apiURL = fmt.Sprintf("%s/api/v1/ielts/writings?id=%d", wc.baseURL, id)
	} else {
		apiURL = fmt.Sprintf("%s/api/v1/writings?id=%d", wc.baseURL, id)
	}

	log.Printf("Fetching writing detail from API: %s", apiURL)

	// Create HTTP request with cookie
	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		errMsg := fmt.Sprintf("Error creating request: %v", err)
		log.Printf(errMsg)
		return fmt.Errorf(errMsg)
	}

	// Add cookie to request
	cookie := wc.getSessionCookie()
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en,vi-VN;q=0.9,vi;q=0.8")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		errMsg := fmt.Sprintf("Error fetching API: %v", err)
		log.Printf(errMsg)
		return fmt.Errorf(errMsg)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errMsg := fmt.Sprintf("API returned status %d", resp.StatusCode)
		log.Printf("%s for ID %d", errMsg, id)
		// Check if redirected to sign in
		if resp.StatusCode == http.StatusFound || resp.StatusCode == http.StatusMovedPermanently {
			location := resp.Header.Get("Location")
			if strings.Contains(location, "/users/sign_in") {
				errMsg = fmt.Sprintf("API redirected to sign_in - cookie may be expired (status %d)", resp.StatusCode)
				log.Printf("Warning: %s", errMsg)
			}
		}
		return fmt.Errorf(errMsg)
	}

	var apiResp models.APIWritingResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		errMsg := fmt.Sprintf("Error decoding API response: %v", err)
		log.Printf(errMsg)
		return fmt.Errorf(errMsg)
	}

	// Use provided metadata or get from stored
	if metadata == nil {
		wc.metadataMutex.Lock()
		metadata = wc.metadata[id]
		wc.metadataMutex.Unlock()

		if metadata == nil {
			log.Printf("Warning: No metadata found for ID %d, using defaults", id)
			metadata = &WritingMetadata{IsIELTS: isIELTS}
		}
	}

	// Get database IDs for category, level, type
	var categoryID, levelID, typeID *int

	if metadata.Category != "" {
		if catID, err := wc.db.GetCategoryIDByName(metadata.Category); err == nil && catID != nil {
			categoryID = catID
		}
	}

	if metadata.Level != "" {
		if lvlID, err := wc.db.GetLevelIDBySlug(metadata.Level); err == nil && lvlID != nil {
			levelID = lvlID
		}
	}

	if metadata.Type != "" {
		if typID, err := wc.db.GetWritingTypeIDBySlug(metadata.Type); err == nil && typID != nil {
			typeID = typID
		}
	}

	// Convert API vocabularies to model vocabularies (extract from details)
	vocabs := make([]models.Vocabulary, 0, len(apiResp.Vocabs))
	for _, av := range apiResp.Vocabs {
		vocabs = append(vocabs, av.ToVocabulary())
	}

	if isIELTS {
		ieltsWriting := &models.IELTSWriting{
			ID:         apiResp.ID,
			Title:      apiResp.Title,
			Paragraph:  apiResp.Paragraph,
			CategoryID: categoryID,
			LevelID:    levelID,
			TypeID:     typeID,
			Vocabs:     vocabs,
			Segments:   apiResp.Segment,
		}
		if err := wc.db.SaveIELTSWriting(ieltsWriting); err != nil {
			errMsg := fmt.Sprintf("Error saving IELTS writing: %v", err)
			log.Printf(errMsg)
			return fmt.Errorf(errMsg)
		} else {
			log.Printf("Saved IELTS writing ID: %d", id)
		}
	} else {
		// Parse attempt count from status if available
		attemptCount := 0
		if metadata.Status != "" {
			// Try to extract attempt count from status badge if present
			// This is a simplified version, you may need to adjust based on actual HTML
		}

		writing := &models.Writing{
			ID:           apiResp.ID,
			Title:        apiResp.Title,
			Paragraph:    apiResp.Paragraph,
			CategoryID:   categoryID,
			LevelID:      levelID,
			TypeID:       typeID,
			Status:       metadata.Status,
			AttemptCount: attemptCount,
			Vocabs:       vocabs,
			Segments:     apiResp.Segment,
		}
		if err := wc.db.SaveWriting(writing); err != nil {
			errMsg := fmt.Sprintf("Error saving writing: %v", err)
			log.Printf(errMsg)
			return fmt.Errorf(errMsg)
		} else {
			log.Printf("Saved writing ID: %d", id)
		}
	}

	return nil
}

// Crawl starts crawling writing exercises
func (wc *WritingCrawler) Crawl(level, writingType string, isIELTS bool) error {
	var startURL string
	if isIELTS {
		startURL = fmt.Sprintf("%s/ielts/%s/%s", wc.baseURL, level, writingType)
	} else {
		startURL = fmt.Sprintf("%s/writing/%s/%s", wc.baseURL, level, writingType)
	}

	log.Printf("🚀 Starting crawl for: %s", startURL)
	log.Printf("📋 Handlers registered: pagy-info (first), exercise-grid, pagination")

	if err := wc.collector.Visit(startURL); err != nil {
		return fmt.Errorf("failed to visit start URL: %w", err)
	}

	return nil
}

// Wait waits for all crawling to complete
func (wc *WritingCrawler) Wait() {
	// Wait for collector to finish
	wc.collector.Wait()

	// Close the queue to signal workers to stop
	close(wc.itemQueue)

	// Wait for all workers to finish
	log.Println("Waiting for workers to finish processing...")
	wc.wg.Wait()
	log.Println("All workers finished")

	// Close error file
	if wc.errorFile != nil {
		wc.errorFile.Close()
		log.Println("Error log saved to crawl_errors.txt")
	}
}
