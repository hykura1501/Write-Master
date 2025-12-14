# Docker Setup Guide

## Quick Start

### 1. Khởi động Database

```bash
docker-compose up -d
```

Lệnh này sẽ:
- Tải image PostgreSQL 15 Alpine
- Tạo container `english_datpmt_db`
- Tự động chạy schema từ `database/schema.sql`
- Expose port 5432

### 2. Kiểm tra Database

```bash
# Xem logs
docker-compose logs -f postgres

# Kiểm tra health
docker-compose ps

# Kết nối database
docker-compose exec postgres psql -U postgres -d english_datpmt
```

### 3. Cấu hình Environment

File `.env` đã được cấu hình sẵn:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/english_datpmt?sslmode=disable
```

## Các Lệnh Thường Dùng

### Quản Lý Container

```bash
# Khởi động
docker-compose up -d

# Dừng
docker-compose down

# Dừng và xóa dữ liệu
docker-compose down -v

# Restart
docker-compose restart

# Xem logs
docker-compose logs -f postgres
```

### Database Operations

```bash
# Kết nối psql
docker-compose exec postgres psql -U postgres -d english_datpmt

# Chạy SQL file
docker-compose exec -T postgres psql -U postgres -d english_datpmt < database/schema.sql

# Backup database
docker-compose exec postgres pg_dump -U postgres english_datpmt > backup.sql

# Restore database
docker-compose exec -T postgres psql -U postgres -d english_datpmt < backup.sql
```

### Xóa Dữ Liệu

```bash
# Xóa tất cả dữ liệu (giữ schema)
docker-compose exec postgres psql -U postgres -d english_datpmt -c "TRUNCATE TABLE writings, ielts_writings, sentences CASCADE;"

# Xóa hoàn toàn và tạo lại
docker-compose down -v
docker-compose up -d
```

## Cấu Hình

### Thay Đổi Port

Nếu port 5432 đã được sử dụng, sửa trong `docker-compose.yml`:

```yaml
ports:
  - "5433:5432"  # Thay đổi 5433 thành port bạn muốn
```

Và cập nhật `.env`:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5433/english_datpmt?sslmode=disable
```

### Thay Đổi Password

Sửa trong `docker-compose.yml`:

```yaml
environment:
  POSTGRES_PASSWORD: your_secure_password
```

Và cập nhật `.env`:

```env
DATABASE_URL=postgres://postgres:your_secure_password@localhost:5432/english_datpmt?sslmode=disable
```

### Persistent Data

Dữ liệu được lưu trong Docker volume `postgres_data`. Để xóa:

```bash
docker-compose down -v
```

## Troubleshooting

### Port Đã Được Sử Dụng

```bash
# Kiểm tra process đang dùng port 5432
sudo lsof -i :5432

# Hoặc thay đổi port trong docker-compose.yml
```

### Container Không Khởi Động

```bash
# Xem logs chi tiết
docker-compose logs postgres

# Kiểm tra container status
docker-compose ps

# Restart container
docker-compose restart postgres
```

### Schema Không Được Chạy

Schema tự động chạy khi container được tạo lần đầu. Nếu cần chạy lại:

```bash
# Xóa và tạo lại
docker-compose down -v
docker-compose up -d
```

### Kết Nối Database Thất Bại

1. Kiểm tra container đang chạy:
   ```bash
   docker-compose ps
   ```

2. Kiểm tra health check:
   ```bash
   docker-compose exec postgres pg_isready -U postgres
   ```

3. Kiểm tra DATABASE_URL trong `.env`

## Production Notes

⚠️ **Lưu ý**: Cấu hình mặc định không phù hợp cho production:

- Password mặc định: `postgres`
- Không có SSL
- Không có backup tự động

Cho production, nên:
- Sử dụng password mạnh
- Bật SSL
- Setup backup tự động
- Sử dụng managed database service (AWS RDS, Google Cloud SQL, etc.)

