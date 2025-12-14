package database

import (
	"database/sql"
	"fmt"
)

// WritingListItem represents a writing item in a list
type WritingListItem struct {
	ID       int
	Title    string
	Category sql.NullString
	Level    sql.NullString
	Type     sql.NullString
	Status   sql.NullString
}

// GetWritingsList retrieves a list of writings with optional filters
func (db *DB) GetWritingsList(levelID, typeID, categoryID *int, limit, offset int) ([]WritingListItem, error) {
	query := `
		SELECT 
			w.id,
			w.title,
			c.name as category,
			l.slug as level,
			wt.slug as type,
			w.status
		FROM writings w
		LEFT JOIN categories c ON w.category_id = c.id
		LEFT JOIN levels l ON w.level_id = l.id
		LEFT JOIN writing_types wt ON w.type_id = wt.id
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if levelID != nil {
		query += fmt.Sprintf(" AND w.level_id = $%d", argPos)
		args = append(args, *levelID)
		argPos++
	}

	if typeID != nil {
		query += fmt.Sprintf(" AND w.type_id = $%d", argPos)
		args = append(args, *typeID)
		argPos++
	}

	if categoryID != nil {
		query += fmt.Sprintf(" AND w.category_id = $%d", argPos)
		args = append(args, *categoryID)
		argPos++
	}

	query += " ORDER BY w.id DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, limit)
		argPos++
		if offset > 0 {
			query += fmt.Sprintf(" OFFSET $%d", argPos)
			args = append(args, offset)
		}
	}

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get writings list: %w", err)
	}
	defer rows.Close()

	var items []WritingListItem
	for rows.Next() {
		var item WritingListItem
		err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Category,
			&item.Level,
			&item.Type,
			&item.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan writing item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetWritingsCount returns the total count of writings matching the filters
func (db *DB) GetWritingsCount(levelID, typeID, categoryID *int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM writings w
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if levelID != nil {
		query += fmt.Sprintf(" AND w.level_id = $%d", argPos)
		args = append(args, *levelID)
		argPos++
	}

	if typeID != nil {
		query += fmt.Sprintf(" AND w.type_id = $%d", argPos)
		args = append(args, *typeID)
		argPos++
	}

	if categoryID != nil {
		query += fmt.Sprintf(" AND w.category_id = $%d", argPos)
		args = append(args, *categoryID)
		argPos++
	}

	var count int
	err := db.conn.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get writings count: %w", err)
	}

	return count, nil
}

// GetIELTSWritingsList retrieves a list of IELTS writings with optional filters
func (db *DB) GetIELTSWritingsList(levelID, typeID, categoryID *int, limit, offset int) ([]WritingListItem, error) {
	query := `
		SELECT 
			iw.id,
			iw.title,
			c.name as category,
			l.slug as level,
			wt.slug as type,
			NULL as status
		FROM ielts_writings iw
		LEFT JOIN categories c ON iw.category_id = c.id
		LEFT JOIN levels l ON iw.level_id = l.id
		LEFT JOIN writing_types wt ON iw.type_id = wt.id
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if levelID != nil {
		query += fmt.Sprintf(" AND iw.level_id = $%d", argPos)
		args = append(args, *levelID)
		argPos++
	}

	if typeID != nil {
		query += fmt.Sprintf(" AND iw.type_id = $%d", argPos)
		args = append(args, *typeID)
		argPos++
	}

	if categoryID != nil {
		query += fmt.Sprintf(" AND iw.category_id = $%d", argPos)
		args = append(args, *categoryID)
		argPos++
	}

	query += " ORDER BY iw.id DESC"

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argPos)
		args = append(args, limit)
		argPos++
		if offset > 0 {
			query += fmt.Sprintf(" OFFSET $%d", argPos)
			args = append(args, offset)
		}
	}

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get ielts writings list: %w", err)
	}
	defer rows.Close()

	var items []WritingListItem
	for rows.Next() {
		var item WritingListItem
		err := rows.Scan(
			&item.ID,
			&item.Title,
			&item.Category,
			&item.Level,
			&item.Type,
			&item.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ielts writing item: %w", err)
		}
		items = append(items, item)
	}

	return items, nil
}

// GetIELTSWritingsCount returns the total count of IELTS writings matching the filters
func (db *DB) GetIELTSWritingsCount(levelID, typeID, categoryID *int) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM ielts_writings iw
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if levelID != nil {
		query += fmt.Sprintf(" AND iw.level_id = $%d", argPos)
		args = append(args, *levelID)
		argPos++
	}

	if typeID != nil {
		query += fmt.Sprintf(" AND iw.type_id = $%d", argPos)
		args = append(args, *typeID)
		argPos++
	}

	if categoryID != nil {
		query += fmt.Sprintf(" AND iw.category_id = $%d", argPos)
		args = append(args, *categoryID)
		argPos++
	}

	var count int
	err := db.conn.QueryRow(query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get ielts writings count: %w", err)
	}

	return count, nil
}
