package id

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	sfom_sql "github.com/sfomuseum/go-database/sql"
	"github.com/sfomuseum/id/sql/tables"
)

type SQLPoolOptions struct {
	DatabaseURI string
	// Table is the name of the pool table. Defaults to DefaultSQLPoolTable.
	Table string
	// NumberedPlaceholders uses $1, $2 style bind variables (PostgreSQL)
	// instead of "?".
	NumberedPlaceholders bool
}

// SQLPool is a database/sql backed Pool implementation. IDs are stored as
// strings and removed in insertion order. It is safe to share a table
// between multiple processes.
type SQLPool[T Id] struct {
	db       *sql.DB
	pushSQL  string
	peekSQL  string
	deleteSQ string
	lenSQL   string
}

var _ Pool[int64] = (*SQLPool[int64])(nil)

func NewSQLPool[T Id](opts *SQLPoolOptions) (*SQLPool[T], error) {

	if opts.DatabaseURI == "" {
		opts.DatabaseURI = "sql://sqlite?dsn=:memory:&cache=shared"
	}

	ctx := context.Background()

	db, err := sfom_sql.OpenWithURI(ctx, opts.DatabaseURI)

	if err != nil {
		return nil, err
	}

	id_pool_table, err := tables.NewIdPoolTableWithDatabase(ctx, db)

	if err != nil {
		return nil, err
	}

	config_opts := &sfom_sql.ConfigureDatabaseOptions{
		CreateTablesIfNecessary: true,
		Tables: []sfom_sql.Table{
			id_pool_table,
		},
	}

	err = sfom_sql.ConfigureDatabase(ctx, db, config_opts)

	if err != nil {
		return nil, err
	}

	ph := func(n int) string {
		if opts.NumberedPlaceholders {
			return fmt.Sprintf("$%d", n)
		}
		return "?"
	}

	table_name := id_pool_table.Name()

	return &SQLPool[T]{
		db:       db,
		pushSQL:  fmt.Sprintf("INSERT INTO %s (id) VALUES (%s)", table_name, ph(1)),
		peekSQL:  fmt.Sprintf("SELECT seq, id FROM %s ORDER BY seq LIMIT 1", table_name),
		deleteSQ: fmt.Sprintf("DELETE FROM %s WHERE seq = %s", table_name, ph(1)),
		lenSQL:   fmt.Sprintf("SELECT COUNT(*) FROM %s", table_name),
	}, nil
}

func (p *SQLPool[T]) Push(ctx context.Context, v T) error {
	_, err := p.db.ExecContext(ctx, p.pushSQL, AsString(v))
	return err
}

func (p *SQLPool[T]) Pop(ctx context.Context) (T, error) {

	var zero T

	// Another consumer may claim the oldest row between our SELECT and
	// DELETE; when that happens (no rows deleted) try again.

	for {
		v, claimed, err := p.tryPop(ctx)

		if err != nil {
			return zero, err
		}

		if claimed {
			return v, nil
		}
	}
}

func (p *SQLPool[T]) tryPop(ctx context.Context) (T, bool, error) {

	var zero T

	tx, err := p.db.BeginTx(ctx, nil)

	if err != nil {
		return zero, false, err
	}

	defer tx.Rollback()

	var (
		seq int64
		str string
	)

	err = tx.QueryRowContext(ctx, p.peekSQL).Scan(&seq, &str)

	if errors.Is(err, sql.ErrNoRows) {
		return zero, false, ErrPoolEmpty
	}

	if err != nil {
		return zero, false, err
	}

	res, err := tx.ExecContext(ctx, p.deleteSQ, seq)

	if err != nil {
		return zero, false, err
	}

	n, err := res.RowsAffected()

	if err != nil {
		return zero, false, err
	}

	if n == 0 {
		return zero, false, nil
	}

	v, err := FromString[T](str)

	if err != nil {
		return zero, false, err
	}

	if err := tx.Commit(); err != nil {
		return zero, false, err
	}

	return v, true, nil
}

func (p *SQLPool[T]) Len(ctx context.Context) (int, error) {
	var n int
	err := p.db.QueryRowContext(ctx, p.lenSQL).Scan(&n)
	return n, err
}

// Close is a no-op; the caller owns the *sql.DB.
func (p *SQLPool[T]) Close() error {
	return p.db.Close()
}
