package id

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
)

// DefaultTicketServerTable is the table used by TicketServerProvider when none is specified.
const DefaultTicketServerTable = "Tickets64"

// DefaultTicketServerStub is the stub value used by TicketServerProvider when none is specified.
const DefaultTicketServerStub = "a"

// TicketServerProviderOptions configures a TicketServerProvider.
//
// The table must already exist. For MySQL, following the Flickr design:
//
//	CREATE TABLE Tickets64 (
//		id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
//		stub CHAR(1) NOT NULL DEFAULT '',
//		PRIMARY KEY (id),
//		UNIQUE KEY stub (stub)
//	) ENGINE=MyISAM;
//
// For SQLite use `id INTEGER PRIMARY KEY AUTOINCREMENT, stub TEXT NOT NULL UNIQUE`.
type TicketServerProviderOptions struct {
	DB *sql.DB
	// Table is the name of the tickets table. Defaults to DefaultTicketServerTable.
	Table string
	// Stub is the value of the single row that is repeatedly replaced.
	// Defaults to DefaultTicketServerStub.
	Stub string
	// StartID is the first ID issued. Defaults to 1.
	StartID int64
	// Increment is the distance between issued IDs. Defaults to 1; use 2 to
	// issue only odd or only even IDs depending on StartID. Every process
	// sharing a table must use the same StartID and Increment.
	Increment int64
}

// TicketServerProvider is a Provider that generates int64 IDs using the
// Flickr "ticket server" pattern: a single row is repeatedly REPLACEd in a
// table with an auto-increment column and the generated key is the ID.
// See https://code.flickr.net/2010/02/08/ticket-servers-distributed-unique-primary-keys-on-the-cheap/
type TicketServerProvider struct {
	db         *sql.DB
	replaceSQL string
	stub       string
	startID    int64
	increment  int64
}

var _ Provider[int64] = (*TicketServerProvider)(nil)

// NewTicketServerProvider creates a TicketServerProvider. The caller retains
// ownership of the database.
func NewTicketServerProvider(opts *TicketServerProviderOptions) (*TicketServerProvider, error) {
	if opts == nil || opts.DB == nil {
		return nil, errors.New("database is required")
	}

	table := opts.Table
	if table == "" {
		table = DefaultTicketServerTable
	}
	if !sqlTableName.MatchString(table) {
		return nil, fmt.Errorf("invalid table name '%s'", table)
	}

	stub := opts.Stub
	if stub == "" {
		stub = DefaultTicketServerStub
	}

	startID, increment := opts.StartID, opts.Increment

	if startID < 0 {
		return nil, errors.New("start ID cannot be negative")
	}
	if increment < 0 {
		return nil, errors.New("increment cannot be negative")
	}
	if startID == 0 {
		startID = 1
	}
	if increment == 0 {
		increment = 1
	}

	return &TicketServerProvider{
		db:         opts.DB,
		replaceSQL: fmt.Sprintf("REPLACE INTO %s (stub) VALUES (?)", table),
		stub:       stub,
		startID:    startID,
		increment:  increment,
	}, nil
}

// NewId replaces the stub row and maps the auto-increment value it was
// assigned (1, 2, 3, ... for a new table) to StartID + (n-1)*Increment. If the
// table's counter is already past 1 the sequence continues from there.
// Result.LastInsertId is tracked per connection so concurrent callers never
// see each other's IDs.
func (p *TicketServerProvider) NewId(ctx context.Context) (int64, error) {
	res, err := p.db.ExecContext(ctx, p.replaceSQL, p.stub)
	if err != nil {
		return 0, fmt.Errorf("failed to replace ticket, %w", err)
	}

	n, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to read ticket ID, %w", err)
	}

	if n < 1 || (n-1) > (math.MaxInt64-p.startID)/p.increment {
		return 0, fmt.Errorf("ticket %d is out of range", n)
	}

	return p.startID + (n-1)*p.increment, nil
}

// Close is a no-op; the caller owns the *sql.DB.
func (p *TicketServerProvider) Close() error {
	return nil
}
