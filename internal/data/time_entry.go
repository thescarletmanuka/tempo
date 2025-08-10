package data

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateTimeEntry(db *sqlx.DB, timeEntry *domain.TimeEntry) error {
	_, err := db.NamedExec(`INSERT INTO time_entries (project_id, start_time, end_time, notes) 
		VALUES (:project_id, :start_time, :end_time, :notes)`, timeEntry)
	return err
}

func GetTimeEntriesByProjectID(db *sqlx.DB, projectID uuid.UUID) ([]domain.TimeEntry, error) {
	var timeEntries []domain.TimeEntry
	err := db.Select(&timeEntries, "SELECT * FROM time_entries WHERE project_id = $1", projectID)
	if err != nil {
		return nil, err
	}
	return timeEntries, nil
}
