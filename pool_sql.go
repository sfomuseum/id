package id

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"regexp"
)

// DefaultSQLPoolTable is the table name used by SQLPool when none is specified.
const DefaultSQLPoolTable = "id_pool"

var sqlTableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// SQLPoolOptions configures a SQLPool.
//
// The table must already exist. For SQLite:
//
//	CREATE TABLE id_pool (
//		seq INTEGER PRIMARY KEY AUTOINCREMENT,
//		id TEXT NOT NULL UNIQUE
//	)
//
// For PostgreSQL use `seq BIGSERIAL PRIMARY KEY` (and set NumberedPlaceholders);
// for MySQL use `seq BIGINT AUTO_INCREMENT PRIMARY KEY`.
type SQLPoolOptions struct {
	DB *sql.DB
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
	ownsDB   bool
}

var _ Pool[int64] = (*SQLPool[int64])(nil)

func NewSQLPool[T Id](opts *SQLPoolOptions) (*SQLPool[T], error) {
	if opts == nil || opts.DB == nil {
		return nil, errors.New("database is required")
	}

	table := opts.Table
	if table == "" {
		table = DefaultSQLPoolTable
	}

	if !sqlTableName.MatchString(table) {
		return nil, fmt.Errorf("invalid table name '%s'", table)
	}

	ph := func(n int) string {
		if opts.NumberedPlaceholders {
			return fmt.Sprintf("$%d", n)
		}
		return "?"
	}

	return &SQLPool[T]{
		db:       opts.DB,
		pushSQL:  fmt.Sprintf("INSERT INTO %s (id) VALUES (%s)", table, ph(1)),
		peekSQL:  fmt.Sprintf("SELECT seq, id FROM %s ORDER BY seq LIMIT 1", table),
		deleteSQ: fmt.Sprintf("DELETE FROM %s WHERE seq = %s", table, ph(1)),
		lenSQL:   fmt.Sprintf("SELECT COUNT(*) FROM %s", table),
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

// Close closes the database only if the pool opened it (see NewPool);
// otherwise the caller owns the *sql.DB.
func (p *SQLPool[T]) Close() error {
	if p.ownsDB {
		return p.db.Close()
	}
	return nil
}

func newSQLPoolFromURI[T Id](ctx context.Context, u *url.URL) (Pool[T], error) {
	q := u.Query()

	driver, dsn := q.Get("driver"), q.Get("dsn")
	if driver == "" || dsn == "" {
		return nil, errors.New("sql pool requires ?driver= and ?dsn= parameters")
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	p, err := NewSQLPool[T](&SQLPoolOptions{
		DB:                   db,
		Table:                q.Get("table"),
		NumberedPlaceholders: q.Get("numbered") == "true",
	})
	if err != nil {
		db.Close()
		return nil, err
	}

	p.ownsDB = true
	return p, nil
}
