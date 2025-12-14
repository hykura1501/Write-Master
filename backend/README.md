# English DatPMT API Server

API server built with Golang and Gin to serve writing exercises, IELTS writings, and sentences data.

## Features

- RESTful API endpoints matching the original website
- PostgreSQL database integration
- CORS support
- Health check endpoint

## API Endpoints

### Writing Exercises

**GET** `/api/v1/writings?id={id}`

Returns a writing exercise by ID.

Example:
```bash
curl "http://localhost:8080/api/v1/writings?id=248"
```

Response:
```json
{
  "id": 248,
  "title": "Let's Talk About Our Favorite Foods!",
  "paragraph": "...",
  "vocabs": [
    {
      "id": 8266,
      "keyword": "pizza",
      "type": "Word",
      "details": {
        "meaning": "...",
        "pronunciation": "/ˈpiːt͡sə/"
      },
      "example": "...",
      "status": null
    }
  ],
  "segment": ["...", "..."]
}
```

### IELTS Writing Exercises

**GET** `/api/v1/ielts/writings?id={id}`

Returns an IELTS writing exercise by ID.

Example:
```bash
curl "http://localhost:8080/api/v1/ielts/writings?id=6738"
```

### Sentences

**POST** `/api/v2/sentences`

Returns sentences filtered by level and category.

Form data:
- `level`: Level slug (beginner, intermediate, advanced)
- `category`: Category ID (integer) or slug (string)

Example:
```bash
curl -X POST "http://localhost:8080/api/v2/sentences" \
  -d "level=beginner&category=1"
```

or

```bash
curl -X POST "http://localhost:8080/api/v2/sentences" \
  -d "level=intermediate&category=law-justice"
```

Response:
```json
[
  {"id": 5811, "text": "Bạn cảm thấy thế nào?"},
  {"id": 5812, "text": "..."}
]
```

### Health Check

**GET** `/health`

Returns server status.

## Setup

### Prerequisites

- Go 1.21 or higher
- PostgreSQL database (shared with crawler)

### Installation

1. Install dependencies:
```bash
go mod download
```

2. Create `.env` file:
```env
DATABASE_URL=postgres://user:password@localhost:5432/english_datpmt?sslmode=disable
PORT=8080
```

3. Run the server:
```bash
go run cmd/api/main.go
```

Or build and run:
```bash
go build -o api cmd/api/main.go
./api
```

## Docker

See `docker-compose.yml` for Docker setup.

## Environment Variables

- `DATABASE_URL`: PostgreSQL connection string (required)
- `PORT`: Server port (default: 8080)

## Project Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go          # API server entry point
├── internal/
│   ├── database/
│   │   ├── db.go            # Database connection
│   │   ├── writings.go      # Writing queries
│   │   └── sentences.go     # Sentence queries
│   ├── handlers/
│   │   ├── writings.go      # Writing API handlers
│   │   └── sentences.go    # Sentence API handlers
│   └── models/
│       └── models.go        # API response models
├── go.mod
└── README.md
```

