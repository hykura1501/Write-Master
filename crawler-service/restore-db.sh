#!/bin/bash

# Database restore script for english_datpmt
# Usage: ./restore-db.sh <backup_file.sql.gz>

set -e

# Configuration
CONTAINER_NAME="test-backup"
DB_NAME="english_datpmt_test_backup"
DB_USER="postgres"
DB_PASSWORD="postgres"
BACKUP_DIR="./backups"

# Check if backup file is provided
if [ -z "$1" ]; then
  echo "❌ Error: Please provide a backup file"
  echo "Usage: ./restore-db.sh <backup_file.sql.gz>"
  echo ""
  echo "Available backups:"
  ls -lh "$BACKUP_DIR"/*.sql.gz 2>/dev/null || echo "No backups found"
  exit 1
fi

BACKUP_FILE="$1"

# Check if file exists
if [ ! -f "$BACKUP_FILE" ]; then
  # Try to find in backup directory
  if [ -f "$BACKUP_DIR/$BACKUP_FILE" ]; then
    BACKUP_FILE="$BACKUP_DIR/$BACKUP_FILE"
  else
    echo "❌ Error: Backup file not found: $BACKUP_FILE"
    exit 1
  fi
fi

echo "⚠️  WARNING: This will replace all data in the database!"
echo "Database: $DB_NAME"
echo "Backup file: $BACKUP_FILE"
read -p "Are you sure you want to continue? (yes/no): " confirm

if [ "$confirm" != "yes" ]; then
  echo "❌ Restore cancelled"
  exit 1
fi

echo "Starting database restore..."

# Check if backup is compressed
if [[ "$BACKUP_FILE" == *.gz ]]; then
  echo "Decompressing backup..."
  TEMP_FILE=$(mktemp)
  gunzip -c "$BACKUP_FILE" > "$TEMP_FILE"
  BACKUP_FILE="$TEMP_FILE"
  CLEANUP_TEMP=true
else
  CLEANUP_TEMP=false
fi

# Restore database
echo "Restoring database..."
docker exec -i -e PGPASSWORD="$DB_PASSWORD" "$CONTAINER_NAME" \
  psql -U "$DB_USER" -d "$DB_NAME" < "$BACKUP_FILE"

# Cleanup temp file if created
if [ "$CLEANUP_TEMP" = true ]; then
  rm -f "$TEMP_FILE"
fi

echo "✅ Database restore completed successfully!"

