package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"

	"github.com/oagudo/outbox"
)

// Outbox represents the outbox service
type Outbox struct {
	Writer *outbox.Writer
}

// NewOutbox creates a new Outbox service
func NewOutbox(db *sql.DB) *Outbox {
	dbCtx := outbox.NewDBContext(db, outbox.SQLDialectPostgres) // Create DBContext with dialect
	writer := outbox.NewWriter(dbCtx)                           // Pass DBContext, no dialect option needed here
	return &Outbox{
		Writer: writer,
	}
}

type Publisher struct {
}

func (p *Publisher) Publish(ctx context.Context, msg *outbox.Message) error {
	msgMetadata := map[string]string{}
	if err := json.Unmarshal(msg.Metadata, &msgMetadata); err != nil {
		log.Printf("failed to unmarshal message metadata: %v", err)
		return err
	}

	// // import cycle!  That generated code should be moved anyhow.
	// if msgMetadata["channel"] == api.ProjectCreatedChannelPath {
	// 	// set rabbit channel
	// }
	// // ...

	return nil
}
