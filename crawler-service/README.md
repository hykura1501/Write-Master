# English DatPMT Crawler

Hệ thống crawl và lưu trữ dữ liệu từ website english.datpmt.com sử dụng Golang và PostgreSQL.

## 🏗️ Kiến Trúc

### Luồng Xử Lý

1. **Crawl HTML List Pages** → Extract IDs và metadata
2. **Fetch API Detail** → Lấy dữ liệu chi tiết qua API
3. **Parse & Transform** → Chuyển đổi dữ liệu
4. **Save to PostgreSQL** → Lưu vào database

### Cấu Trúc Database

- **categories**: 20 danh mục chủ đề
- **levels**: 3 cấp độ (Beginner, Intermediate, Advanced)
- **writing_types**: Loại bài viết (Email, Essay, Letter, etc.)
- **writings**: Bài viết Writing thường
- **ielts_writings**: Bài viết IELTS Writing
- **sentences**: Câu mẫu
- **vocabularies**: Từ vựng (shared)
- **writing_segments / ielts_writing_segments**: Phân đoạn câu
- **writing_vocabs / ielts_writing_vocabs**: Liên kết bài viết - từ vựng

## 📦 Cài Đặt

### Yêu Cầu

- Go 1.21+
- Docker & Docker Compose (khuyến nghị) hoặc PostgreSQL 12+

### Setup với Docker Compose (Khuyến nghị)

1. **Clone repository và cài đặt dependencies:**

```bash
go mod download
```

2. **Khởi động PostgreSQL với Docker Compose:**

```bash
docker-compose up -d
```

Database sẽ tự động:
- Tạo database `english_datpmt`
- Chạy schema từ `database/schema.sql`
- Sẵn sàng sử dụng tại `localhost:5432`

3. **Tạo file `.env`:**

```bash
cp .env.example .env
# DATABASE_URL đã được cấu hình sẵn cho Docker Compose
```

### Setup với PostgreSQL Local

1. **Clone repository và cài đặt dependencies:**

```bash
go mod download
```

2. **Tạo database:**

```bash
createdb english_datpmt
```

3. **Chạy schema:**

```bash
psql english_datpmt < database/schema.sql
```

4. **Tạo file `.env`:**

```bash
cp .env.example .env
# Chỉnh sửa DATABASE_URL trong .env
```

## 🚀 Sử Dụng

### Crawl Tất Cả Dữ Liệu

```bash
go run cmd/crawler/main.go -type=all
```

### Crawl Chỉ Writing

```bash
go run cmd/crawler/main.go -type=writing
```

### Crawl Chỉ IELTS Writing

```bash
go run cmd/crawler/main.go -type=ielts
```

### Crawl Chỉ Sentences

```bash
go run cmd/crawler/main.go -type=sentence
```

### Crawl Theo Level và Type

```bash
# Writing: beginner level, email type
go run cmd/crawler/main.go -type=writing -level=beginner -writing-type=email

# IELTS Writing: beginner level, task1
go run cmd/crawler/main.go -type=ielts -level=beginner -writing-type=task1

# Sentence: tự động crawl tất cả categories
go run cmd/crawler/main.go -type=sentence
```

### Build Binary

```bash
go build -o crawler cmd/crawler/main.go
./crawler -type=all
```

## 📋 Các Loại Dữ Liệu

### 1. Writing

**URL Pattern**: `/writing/{level}/{type}`
- **Levels**: `beginner`, `intermediate`, `advanced`
- **Types**: `email`, `essay`, `letter`, `report`, `article`, `diary`, `story`

**Cách hoạt động:**
- Crawl list pages và extract ID, title, category từ HTML
- Fetch detail qua API: `/api/v1/writings?id={id}`
- Lưu vào database với đầy đủ: title, paragraph, vocabs, segments

**Dữ liệu lưu:**
- Writing record với metadata (category, level, type)
- Segments (từng câu)
- Vocabularies (từ vựng)
- Relationships (writing-vocab)

### 2. IELTS Writing

**URL Pattern**: `/ielts/{level}/{task}`
- **Levels**: `beginner`, `intermediate`, `advanced`
- **Tasks**: `task1`, `task2`

**Cách hoạt động:**
- Crawl list pages và extract ID, title, category từ HTML
- Fetch detail qua API: `/api/v1/ielts/writings?id={id}`
- Lưu vào database với đầy đủ: title, paragraph, vocabs, segments

**Dữ liệu lưu:**
- IELTS Writing record với metadata (category, level, task)
- Segments (từng câu)
- Vocabularies (từ vựng)
- Relationships (ielts-writing-vocab)

### 3. Sentence

**URL Pattern**: `/sentence/{level}/{category-slug}`
- **Levels**: `beginner`, `intermediate`, `advanced`
- **Category Slugs**: `personal-communication`, `everyday-life`, `law-justice`, etc. (20 categories)

**Cách hoạt động:**
- Không có detail page riêng
- Fetch trực tiếp từ API: `/api/v2/sentences?level={level}&category={categoryId}`
- Category ID được resolve từ category slug trong database
- Lưu batch vào database

**Dữ liệu lưu:**
- Sentence records với category và level

## 🔧 Cấu Hình

### Environment Variables

- `DATABASE_URL`: PostgreSQL connection string
- `BASE_URL`: Base URL của website (mặc định: https://english.datpmt.com)
- `SESSION_COOKIE`: Session cookie để truy cập API (optional, có giá trị mặc định)

### Command Line Flags

- `-type`: Loại crawl (writing, ielts, sentence, all)
- `-level`: Level cụ thể (beginner, intermediate, advanced)
- `-writing-type`: Loại bài viết 
  - Writing: `email`, `essay`, `letter`, `report`, `article`, `diary`, `story`
  - IELTS: `task1`, `task2`
- `-force`: Force re-crawl (chưa implement)
- `-db`: Database connection string (override env)

## 📊 Database Schema

Xem file `database/schema.sql` để biết chi tiết schema.

### Các Bảng Chính

- `writings`: Bài viết Writing
- `ielts_writings`: Bài viết IELTS
- `sentences`: Câu mẫu
- `vocabularies`: Từ vựng
- `categories`: Danh mục (20 categories)
- `levels`: Cấp độ (3 levels)
- `writing_types`: Loại bài viết

## 🐳 Docker Compose

### Khởi động Database

```bash
# Khởi động PostgreSQL
docker-compose up -d

# Xem logs
docker-compose logs -f postgres

# Dừng database
docker-compose down

# Dừng và xóa dữ liệu
docker-compose down -v
```

### Kết nối Database

```bash
# Kết nối bằng psql
docker-compose exec postgres psql -U postgres -d english_datpmt

# Hoặc từ máy local
psql postgres://postgres:postgres@localhost:5432/english_datpmt
```

## 🔄 Crawl Lại Dữ Liệu

Hiện tại hệ thống sử dụng `ON CONFLICT DO UPDATE` để update dữ liệu đã tồn tại. Để crawl lại hoàn toàn:

1. Xóa dữ liệu cũ trong database
2. Chạy lại crawler

Hoặc sử dụng SQL:

```sql
TRUNCATE TABLE writings, ielts_writings, sentences CASCADE;
```

Với Docker Compose:

```bash
docker-compose exec postgres psql -U postgres -d english_datpmt -c "TRUNCATE TABLE writings, ielts_writings, sentences CASCADE;"
```

## 🛠️ Mở Rộng

### Thêm Loại Nội Dung Mới

1. Tạo bảng mới trong `database/schema.sql`
2. Tạo model trong `internal/models/`
3. Tạo database functions trong `internal/database/`
4. Tạo crawler trong `internal/crawler/`
5. Đăng ký vào `cmd/crawler/main.go`

### Thêm API Server

Có thể tạo API server để serve dữ liệu từ database:

```bash
go run cmd/api/main.go
```

## 📝 Logs

Crawler sẽ log:
- URLs đang crawl
- Số lượng items đã crawl
- Errors nếu có

## ⚠️ Lưu Ý

- Crawler có rate limiting (1 request/second) để tránh overload server
- Sử dụng async crawling để tăng tốc độ
- Database có indexes để tối ưu query performance
- Sử dụng transactions để đảm bảo data consistency

## 📄 License

MIT

