# Kiến Trúc Hệ Thống Crawl Dữ Liệu

## 1. Tổng Quan Kiến Trúc

```
┌─────────────────┐
│   HTML List     │  ← Crawl bằng gocolly
│   Pages         │
└────────┬────────┘
         │ Extract IDs + Metadata
         ▼
┌─────────────────┐
│   API Backend   │  ← Fetch detail data
│   /api/v1/...   │
└────────┬────────┘
         │ JSON Response
         ▼
┌─────────────────┐
│   Parser        │  ← Parse & Transform
│   Layer         │
└────────┬────────┘
         │ Structured Data
         ▼
┌─────────────────┐
│  PostgreSQL     │  ← Store data
│  Database       │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   API Server    │  ← Serve data (future)
│   (Optional)    │
└─────────────────┘
```

## 2. Luồng Xử Lý Dữ Liệu

### 2.1. Writing & IELTS Writing

1. **Crawl List Pages**
   - Bắt đầu từ: `/writing/{level}/{type}` hoặc `/ielts/{level}/{type}`
   - Phát hiện phân trang tự động
   - Extract: ID, title, category, level, type từ HTML

2. **Fetch Detail via API**
   - Gọi: `/api/v1/writings?id={id}` hoặc `/api/v1/ielts/writings?id={id}`
   - Parse JSON response
   - Extract: paragraph, vocabs, segments

3. **Lưu Database**
   - Kiểm tra duplicate bằng ID
   - Insert/Update vào các bảng tương ứng

### 2.2. Sentence

1. **Crawl Selection Pages**
   - Bắt đầu từ: `/sentence`
   - Phát hiện level và category từ UI

2. **Fetch List via API**
   - Gọi: `/api/v2/sentences?level={level}&category={category}`
   - Parse JSON array response

3. **Lưu Database**
   - Insert batch sentences với metadata

## 3. Cấu Trúc Database

### 3.1. Phân Cấp Danh Mục

```
categories (20 categories)
  ├── levels (beginner, intermediate, advanced)
  └── types (email, essay, letter, etc.)
```

### 3.2. Bảng Chính

- **categories**: Danh mục chủ đề (Personal & Communication, etc.)
- **levels**: Cấp độ (Beginner, Intermediate, Advanced)
- **writing_types**: Loại bài viết (Email, Essay, Letter, etc.)
- **writings**: Bài viết Writing
- **ielts_writings**: Bài viết IELTS
- **sentences**: Câu mẫu
- **vocabularies**: Từ vựng (shared)
- **writing_vocabs**: Liên kết Writing - Vocabulary
- **ielts_writing_vocabs**: Liên kết IELTS Writing - Vocabulary

## 4. Chiến Lược Crawl

### 4.1. Tránh Duplicate

- Sử dụng `UNIQUE` constraint trên `id` trong database
- Kiểm tra `id` trước khi insert
- Sử dụng `ON CONFLICT DO UPDATE` cho upsert

### 4.2. Xử Lý Phân Trang

- Parse pagination từ HTML
- Queue tất cả pages vào colly
- Sử dụng `colly.OnHTML` để extract links

### 4.3. Rate Limiting

- Delay giữa các requests (1-2 giây)
- Sử dụng colly's `LimitRule`
- Retry mechanism cho failed requests

### 4.4. Error Handling

- Log errors vào file
- Continue crawl khi gặp lỗi
- Track failed items để retry sau

## 5. Mở Rộng

### 5.1. Thêm Loại Nội Dung Mới

1. Tạo bảng mới trong database
2. Tạo crawler mới implement `Crawler` interface
3. Đăng ký vào main application

### 5.2. Crawl Lại Dữ Liệu

- Sử dụng flag `--force` để overwrite existing data
- Hoặc xóa dữ liệu cũ trước khi crawl
- Incremental update: chỉ crawl items mới

### 5.3. API Server (Future)

- RESTful API để serve data
- GraphQL endpoint
- Search và filter functionality

