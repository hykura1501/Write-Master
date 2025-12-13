# Changelog

## [Updated] - 2025-12-14

### Cập nhật theo cấu trúc URL thực tế

#### IELTS Writing
- **Thay đổi**: Sử dụng `task1` và `task2` thay vì `email`, `essay`, etc.
- **URL Pattern**: `/ielts/{level}/{task}` (ví dụ: `/ielts/beginner/task1`)
- **Database**: Thêm `task1` và `task2` vào `writing_types` table

#### Sentence
- **Thay đổi**: Crawl theo category slug thay vì chỉ category ID
- **URL Pattern**: `/sentence/{level}/{category-slug}` (ví dụ: `/sentence/intermediate/law-justice`)
- **Crawler**: Hỗ trợ cả category ID và category slug
- **Categories**: Sử dụng slug từ database (20 categories)

#### Writing
- **Không thay đổi**: Vẫn sử dụng `/writing/{level}/{type}`
- **Types**: `email`, `essay`, `letter`, `report`, `article`, `diary`, `story`

### Database Schema Updates

- Thêm `task1` và `task2` vào `writing_types`
- Thêm `diary` và `story` vào `writing_types`
- Tất cả categories đã có slug trong database

### Code Changes

1. **`cmd/crawler/main.go`**:
   - IELTS Writing: Sử dụng `task1`, `task2` thay vì `email`, `essay`
   - Writing: Thêm `diary`, `story` vào danh sách types

2. **`internal/crawler/sentence.go`**:
   - Method `Crawl()`: Hỗ trợ cả `int` (category ID) và `string` (category slug)
   - Method `CrawlAll()`: Sử dụng category slugs thay vì category IDs

3. **`internal/database/writings.go`**:
   - Thêm method `GetCategoryIDBySlug()` để resolve category ID từ slug

4. **`database/schema.sql`**:
   - Thêm `task1`, `task2`, `diary`, `story` vào `writing_types`

