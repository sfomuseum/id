package tables

import (
	"context"
	"database/sql"
	"fmt"

	sfom_sql "github.com/sfomuseum/go-database/sql"
)

const ID_POOL_TABLE_NAME string = "id_pool"

type IdPoolTable struct {
	sfom_sql.Table
	name string
}

func NewIdPoolTableWithDatabase(ctx context.Context, db *sql.DB) (sfom_sql.Table, error) {

	t, err := NewIdPoolTable(ctx)

	if err != nil {
		return nil, fmt.Errorf("Failed to create '%s' table, %w", ID_POOL_TABLE_NAME, err)
	}

	err = t.InitializeTable(ctx, db)

	if err != nil {
		return nil, sfom_sql.InitializeTableError(t, err)
	}

	return t, nil
}

func NewIdPoolTable(ctx context.Context) (sfom_sql.Table, error) {

	t := IdPoolTable{
		name: ID_POOL_TABLE_NAME,
	}

	return &t, nil
}

func (t *IdPoolTable) Name() string {
	return t.name
}

func (t *IdPoolTable) Schema(db *sql.DB) (string, error) {
	return sfom_sql.LoadSchema(db, SCHEMA_FS, ID_POOL_TABLE_NAME)
}

func (t *IdPoolTable) InitializeTable(ctx context.Context, db *sql.DB) error {
	return sfom_sql.CreateTableIfNecessary(ctx, db, t)
}

func (t *IdPoolTable) IndexRecord(ctx context.Context, db *sql.DB, tx *sql.Tx, i any) error {
	return fmt.Errorf("Not implemented")
}
