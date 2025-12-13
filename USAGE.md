# Hướng Dẫn Sử Dụng

## Tổng Quan

Hệ thống crawl dữ liệu từ english.datpmt.com với 3 loại nội dung:
1. **Writing**: Bài viết Writing thường
2. **IELTS Writing**: Bài viết IELTS Writing
3. **Sentence**: Câu mẫu

## Cài Đặt

### 1. Database Setup

```bash
# Tạo database
createdb english_datpmt

# Chạy schema
psql english_datpmt < database/schema.sql
```

### 2. Cấu Hình

Tạo file `.env`:

```bash
DATABASE_URL=postgres://user:password@localhost:5432/english_datpmt?sslmode=disable
```

### 3. Build

```bash
go build -o crawler cmd/crawler/main.go
```

## Sử Dụng

### Crawl Tất Cả

```bash
./crawler -type=all
```

### Crawl Chỉ Writing

```bash
./crawler -type=writing
```

### Crawl Chỉ IELTS Writing

```bash
./crawler -type=ielts
```

### Crawl Chỉ Sentences

```bash
./crawler -type=sentence
```

### Crawl Theo Level và Type

```bash
# Chỉ crawl beginner level, email type
./crawler -type=writing -level=beginner -writing-type=email
```

## Cách Hoạt Động

### Writing & IELTS Writing

1. **Crawl List Pages**: 
   - Bắt đầu từ `/writing/{level}/{type}` hoặc `/ielts/{level}/{type}`
   - Extract ID, title, category, level, type từ HTML
   - Phát hiện và crawl tất cả phân trang

2. **Fetch Detail via API**:
   - Gọi `/api/v1/writings?id={id}` hoặc `/api/v1/ielts/writings?id={id}`
   - Lấy dữ liệu: paragraph, vocabs, segments

3. **Lưu Database**:
   - Lưu writing/IELTS writing với metadata (category, level, type)
   - Lưu segments (từng câu)
   - Lưu vocabularies và relationships

### Sentence

1. **Fetch từ API**:
   - Gọi `/api/v2/sentences?level={level}&category={category}`
   - Lấy danh sách sentences

2. **Lưu Database**:
   - Lưu batch với category và level

## Kiến Trúc

```
┌─────────────────┐
│   HTML List     │  ← gocolly crawl
│   Pages         │
└────────┬────────┘
         │ Extract IDs + Metadata
         ▼
┌─────────────────┐
│   API Backend   │  ← HTTP GET
│   /api/v1/...   │
└────────┬────────┘
         │ JSON Response
         ▼
┌─────────────────┐
│   Parser        │  ← Transform data
│   Layer         │
└────────┬────────┘
         │ Structured Data
         ▼
┌─────────────────┐
│  PostgreSQL     │  ← Save with metadata
│  Database       │
└─────────────────┘
```

## Database Schema

### Bảng Chính

- `writings`: Bài viết Writing
- `ielts_writings`: Bài viết IELTS
- `sentences`: Câu mẫu
- `vocabularies`: Từ vựng (shared)
- `categories`: 20 danh mục
- `levels`: 3 cấp độ
- `writing_types`: Loại bài viết

### Relationships

- `writing_segments`: Phân đoạn câu của Writing
- `ielts_writing_segments`: Phân đoạn câu của IELTS Writing
- `writing_vocabs`: Liên kết Writing - Vocabulary
- `ielts_writing_vocabs`: Liên kết IELTS Writing - Vocabulary

## Xử Lý Dữ Liệu

### Tránh Duplicate

- Sử dụng `ON CONFLICT DO UPDATE` trong PostgreSQL
- Kiểm tra ID trước khi insert
- Update dữ liệu nếu đã tồn tại

### Rate Limiting

- Delay 1 giây giữa các requests
- Parallelism: 2 requests đồng thời
- Sử dụng colly's LimitRule

### Error Handling

- Log errors nhưng tiếp tục crawl
- Retry mechanism (có thể thêm sau)
- Track failed items

## Mở Rộng

### Thêm Loại Nội Dung Mới

1. Tạo bảng mới trong `database/schema.sql`
2. Tạo model trong `internal/models/`
3. Tạo database functions trong `internal/database/`
4. Tạo crawler trong `internal/crawler/`
5. Đăng ký vào `cmd/crawler/main.go`

### Crawl Lại Dữ Liệu

```sql
-- Xóa dữ liệu cũ
TRUNCATE TABLE writings, ielts_writings, sentences CASCADE;

-- Chạy lại crawler
./crawler -type=all
```

## Troubleshooting

### Lỗi Database Connection

- Kiểm tra `DATABASE_URL` trong `.env`
- Đảm bảo PostgreSQL đang chạy
- Kiểm tra quyền truy cập database

### Lỗi Crawl

- Kiểm tra kết nối internet
- Kiểm tra website có thay đổi cấu trúc HTML không
- Xem logs để biết URL nào bị lỗi

### Dữ Liệu Không Đầy Đủ

- Kiểm tra metadata (category, level, type) có được extract đúng không
- Kiểm tra API response có đầy đủ không
- Xem logs để biết items nào bị skip

