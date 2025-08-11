package data

import (
	"context"

	"github.com/google/uuid"
	"github.com/oagudo/outbox"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateTimeEntryFunc(timeEntry *domain.TimeEntry) func(ctx context.Context, db outbox.TxQueryer) error {
	return func(ctx context.Context, db outbox.TxQueryer) error {
		query := `INSERT INTO time_entries (id, project_id, start_time, end_time, notes)
			VALUES ($1, $2, $3, $4, $5) RETURNING *`
		_, err := db.ExecContext(context.Background(), query, timeEntry.ID, timeEntry.ProjectID, timeEntry.StartTime, timeEntry.EndTime, timeEntry.Notes)
		return err
	}
}

func GetTimeEntriesByProjectID(db Querier, projectID uuid.UUID) ([]domain.TimeEntry, error) {
	var timeEntries []domain.TimeEntry
	err := db.SelectContext(context.Background(), &timeEntries, "SELECT * FROM time_entries WHERE project_id = $1", projectID)
	if err != nil {
		return nil, err
	}
	return timeEntries, nil
}
