package data

import (
	"context"

	"github.com/google/uuid"
	"github.com/oagudo/outbox"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateProjectFunc(project *domain.Project) func(ctx context.Context, db outbox.TxQueryer) error {
	return func(ctx context.Context, db outbox.TxQueryer) error {
		query := `INSERT INTO projects (id, user_id, name, description)
			VALUES ($1, $2, $3, $4) RETURNING *`
		_, err := db.ExecContext(context.Background(), query, project.ID, project.UserID, project.Name, project.Description)
		return err
	}
}

func GetProjectsByUserID(db Querier, userID uuid.UUID) ([]domain.Project, error) {
	var projects []domain.Project
	err := db.SelectContext(context.Background(), &projects, "SELECT * FROM projects WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func ProjectBelongsToUser(db Querier, projectID, userID uuid.UUID) (bool, error) {
	var count int
	err := db.GetContext(context.Background(), &count, "SELECT COUNT(*) FROM projects WHERE id = $1 AND user_id = $2", projectID, userID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
