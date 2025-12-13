package main

import (
	"flag"
	"log"
	"os"
	"strings"

	"english-datpmt-crawler/internal/crawler"
	"english-datpmt-crawler/internal/database"

	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Parse command line flags
	var (
		dbURL       = flag.String("db", "", "PostgreSQL connection string")
		crawlType   = flag.String("type", "all", "Type to crawl: writing, ielts, sentence, all")
		level       = flag.String("level", "", "Level to crawl: beginner, intermediate, advanced (optional)")
		writingType = flag.String("writing-type", "", "Writing type: email, essay, letter, etc. (optional)")
		_           = flag.Bool("force", false, "Force re-crawl existing data (not implemented yet)")
	)
	flag.Parse()

	// Get database URL from env or flag
	if *dbURL == "" {
		*dbURL = os.Getenv("DATABASE_URL")
		if *dbURL == "" {
			log.Fatal("Database URL is required. Set DATABASE_URL env var or use -db flag")
		}
	}

	// Connect to database
	db, err := database.NewDB(*dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	baseURL := "https://english.datpmt.com"

	// Execute crawl based on type
	switch strings.ToLower(*crawlType) {
	case "writing":
		crawlWriting(db, baseURL, *level, *writingType, false)
	case "ielts":
		crawlWriting(db, baseURL, *level, *writingType, true)
	case "sentence":
		crawlSentences(db, baseURL)
	case "all":
		crawlAll(db, baseURL, *level, *writingType)
	default:
		log.Fatalf("Unknown crawl type: %s", *crawlType)
	}

	log.Println("Crawling completed!")
}

func crawlWriting(db *database.DB, baseURL, level, writingType string, isIELTS bool) {
	levels := []string{"beginner", "intermediate", "advanced"}

	var writingTypes []string
	if isIELTS {
		// IELTS Writing uses task1 and task2
		writingTypes = []string{"task1", "task2"}
	} else {
		// Regular Writing uses email, essay, letter, etc.
		writingTypes = []string{"email", "essay", "report", "article", "diary", "story"}
	}

	// If specific level/type provided, use only that
	if level != "" {
		levels = []string{level}
	}
	if writingType != "" {
		writingTypes = []string{writingType}
	}

	writingCrawler := crawler.NewWritingCrawler(db, baseURL)

	for _, lvl := range levels {
		for _, wt := range writingTypes {
			prefix := "Writing"
			if isIELTS {
				prefix = "IELTS Writing"
			}
			log.Printf("Crawling %s: level=%s, type=%s", prefix, lvl, wt)

			if err := writingCrawler.Crawl(lvl, wt, isIELTS); err != nil {
				log.Printf("Error crawling %s/%s: %v", lvl, wt, err)
			}
		}
	}

	writingCrawler.Wait()
}

func crawlSentences(db *database.DB, baseURL string) {
	sentenceCrawler := crawler.NewSentenceCrawler(db, baseURL)

	log.Println("Crawling all sentences...")
	if err := sentenceCrawler.CrawlAll(); err != nil {
		log.Printf("Error crawling sentences: %v", err)
	}
}

func crawlAll(db *database.DB, baseURL, level, writingType string) {
	log.Println("Starting full crawl...")

	// Crawl Writing
	log.Println("=== Crawling Writing ===")
	crawlWriting(db, baseURL, level, writingType, false)

	// Crawl IELTS Writing
	log.Println("=== Crawling IELTS Writing ===")
	crawlWriting(db, baseURL, level, writingType, true)

	// Crawl Sentences
	log.Println("=== Crawling Sentences ===")
	crawlSentences(db, baseURL)
}
