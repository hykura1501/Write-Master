#!/bin/bash

# Database backup script for english_datpmt
# Usage: ./backup-db.sh [backup_name]

set -e

# Configuration
CONTAINER_NAME="english_datpmt_db"
DB_NAME="english_datpmt"
DB_USER="postgres"
DB_PASSWORD="postgres"
BACKUP_DIR="./backups"

# Create backup directory if it doesn't exist
mkdir -p "$BACKUP_DIR"

# Generate backup filename with timestamp
if [ -z "$1" ]; then
  BACKUP_NAME="backup_$(date +%Y%m%d_%H%M%S).sql"
else
  BACKUP_NAME="$1.sql"
fi

BACKUP_PATH="$BACKUP_DIR/$BACKUP_NAME"

echo "Starting database backup..."
echo "Database: $DB_NAME"
echo "Backup file: $BACKUP_PATH"

# Perform backup using pg_dump
docker exec -e PGPASSWORD="$DB_PASSWORD" "$CONTAINER_NAME" \
  pg_dump -U "$DB_USER" -d "$DB_NAME" -F p > "$BACKUP_PATH"

# Compress the backup
echo "Compressing backup..."
gzip -f "$BACKUP_PATH"
BACKUP_PATH="${BACKUP_PATH}.gz"

# Get file size
FILE_SIZE=$(du -h "$BACKUP_PATH" | cut -f1)

echo "✅ Backup completed successfully!"
echo "📁 Backup location: $BACKUP_PATH"
echo "📊 Backup size: $FILE_SIZE"

# Optional: Keep only last 7 backups
echo "Cleaning old backups (keeping last 7)..."
cd "$BACKUP_DIR"
ls -t backup_*.sql.gz 2>/dev/null | tail -n +8 | xargs -r rm -f
echo "✅ Cleanup completed"

