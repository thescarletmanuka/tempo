package outbox

import (
	"database/sql"

	"github.com/oagudo/outbox"
)

// Outbox represents the outbox service
type Outbox struct {
	Writer *outbox.Writer
}

// NewOutbox creates a new Outbox service
func NewOutbox(db *sql.DB) *Outbox {
	dbCtx := outbox.NewDBContext(db, outbox.SQLDialectPostgres) // Create DBContext with dialect
	writer := outbox.NewWriter(dbCtx) // Pass DBContext, no dialect option needed here
	return &Outbox{
		Writer: writer,
	}
}
