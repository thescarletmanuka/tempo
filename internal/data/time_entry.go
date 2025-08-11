package data

import (
	"context"
	"github.com/google/uuid"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateTimeEntry(db Querier, timeEntry *domain.TimeEntry) (*domain.TimeEntry, error) {
	var createdTimeEntry domain.TimeEntry
	query := `INSERT INTO time_entries (project_id, start_time, end_time, notes)
		VALUES ($1, $2, $3, $4) RETURNING *`
	err := db.GetContext(context.Background(), &createdTimeEntry, query, timeEntry.ProjectID, timeEntry.StartTime, timeEntry.EndTime, timeEntry.Notes)
	if err != nil {
		return nil, err
	}
	return &createdTimeEntry, nil
}

func GetTimeEntriesByProjectID(db Querier, projectID uuid.UUID) ([]domain.TimeEntry, error) {
	var timeEntries []domain.TimeEntry
	err := db.SelectContext(context.Background(), &timeEntries, "SELECT * FROM time_entries WHERE project_id = $1", projectID)
	if err != nil {
		return nil, err
	}
	return timeEntries, nil
}
