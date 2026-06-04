package database

import (
	"context"
	"fmt"
	"strings"
)

type QueryResult struct {
	Columns  []string                 `json:"columns"`
	Rows     []map[string]interface{} `json:"rows"`
	RowCount int                      `json:"row_count"`
}

type TableInfo struct {
	TableName string `json:"table_name"`
	TableType string `json:"table_type"`
}

type ColumnSchema struct {
	Column       string  `json:"column"`
	Type         string  `json:"type"`
	Nullable     bool    `json:"nullable"`
	IsPrimaryKey bool    `json:"is_primary_key"`
	IsForeignKey bool    `json:"is_foreign_key"`
	DefaultValue *string `json:"default_value,omitempty"`
}

type TableSchema struct {
	TableName string         `json:"table_name"`
	Columns   []ColumnSchema `json:"columns"`
}

type ForeignKey struct {
	ConstraintName   string `json:"constraint_name"`
	Column           string `json:"column"`
	ReferencedTable  string `json:"referenced_table"`
	ReferencedColumn string `json:"referenced_column"`
}

func isReadOnly(query string) bool {
	q := strings.TrimSpace(query)
	if q == "" {
		return false
	}
	upper := strings.ToUpper(q)
	prefixes := []string{"SELECT", "SHOW", "DESCRIBE", "DESC", "EXPLAIN", "WITH"}
	for _, p := range prefixes {
		if strings.HasPrefix(upper, p) {
			return true
		}
	}
	return false
}

func ExecuteQuery(ctx context.Context, query string) (*QueryResult, error) {
	if !isReadOnly(query) {
		return nil, fmt.Errorf("only read-only queries are allowed (SELECT, SHOW, DESCRIBE, EXPLAIN, WITH)")
	}

	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query execution failed: %w", err)
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(columns))
		pointers := make([]interface{}, len(columns))
		for i := range values {
			pointers[i] = &values[i]
		}

		if err := rows.Scan(pointers...); err != nil {
			return nil, fmt.Errorf("row scan failed: %w", err)
		}

		row := make(map[string]interface{})
		for i, col := range columns {
			val := values[i]
			b, ok := val.([]byte)
			if ok {
				row[col] = string(b)
			} else {
				row[col] = val
			}
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return &QueryResult{
		Columns:  columns,
		Rows:     results,
		RowCount: len(results),
	}, nil
}

func ListTables(ctx context.Context) ([]TableInfo, error) {
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT TABLE_NAME, TABLE_TYPE
		FROM INFORMATION_SCHEMA.TABLES
		WHERE TABLE_SCHEMA = DATABASE()
		  AND TABLE_TYPE IN ('BASE TABLE', 'VIEW')
		ORDER BY TABLE_NAME
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list tables: %w", err)
	}
	defer rows.Close()

	var tables []TableInfo
	for rows.Next() {
		var t TableInfo
		if err := rows.Scan(&t.TableName, &t.TableType); err != nil {
			return nil, fmt.Errorf("failed to scan table row: %w", err)
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

func GetTableSchema(ctx context.Context, tableName string) (*TableSchema, error) {
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	// columns
	rows, err := db.QueryContext(ctx, `
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE, COLUMN_DEFAULT, COLUMN_TYPE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
		ORDER BY ORDINAL_POSITION
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns: %w", err)
	}

	type rawColumn struct {
		name         string
		dataType     string
		isNullable   string
		defaultValue *string
		columnType   string
	}

	var cols []rawColumn
	for rows.Next() {
		var c rawColumn
		if err := rows.Scan(&c.name, &c.dataType, &c.isNullable, &c.defaultValue, &c.columnType); err != nil {
			rows.Close()
			return nil, fmt.Errorf("failed to scan column row: %w", err)
		}
		cols = append(cols, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// primary keys
	pkRows, err := db.QueryContext(ctx, `
		SELECT COLUMN_NAME
		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND CONSTRAINT_NAME = 'PRIMARY'
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get primary keys: %w", err)
	}

	pkSet := make(map[string]bool)
	for pkRows.Next() {
		var colName string
		pkRows.Scan(&colName)
		pkSet[colName] = true
	}
	pkRows.Close()

	// foreign keys
	fkRows, err := db.QueryContext(ctx, `
		SELECT COLUMN_NAME
		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND REFERENCED_TABLE_NAME IS NOT NULL
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}

	fkSet := make(map[string]bool)
	for fkRows.Next() {
		var colName string
		fkRows.Scan(&colName)
		fkSet[colName] = true
	}
	fkRows.Close()

	schema := &TableSchema{
		TableName: tableName,
		Columns:   make([]ColumnSchema, len(cols)),
	}
	for i, c := range cols {
		schema.Columns[i] = ColumnSchema{
			Column:       c.name,
			Type:         c.columnType,
			Nullable:     c.isNullable == "YES",
			IsPrimaryKey: pkSet[c.name],
			IsForeignKey: fkSet[c.name],
			DefaultValue: c.defaultValue,
		}
	}

	return schema, nil
}

func GetTableRelations(ctx context.Context, tableName string) ([]ForeignKey, error) {
	db, err := GetDB()
	if err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	rows, err := db.QueryContext(ctx, `
		SELECT COLUMN_NAME, CONSTRAINT_NAME, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
		WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ? AND REFERENCED_TABLE_NAME IS NOT NULL
	`, tableName)
	if err != nil {
		return nil, fmt.Errorf("failed to get foreign keys: %w", err)
	}
	defer rows.Close()

	var fks []ForeignKey
	for rows.Next() {
		var fk ForeignKey
		if err := rows.Scan(&fk.Column, &fk.ConstraintName, &fk.ReferencedTable, &fk.ReferencedColumn); err != nil {
			return nil, fmt.Errorf("failed to scan foreign key row: %w", err)
		}
		fks = append(fks, fk)
	}
	return fks, rows.Err()
}
