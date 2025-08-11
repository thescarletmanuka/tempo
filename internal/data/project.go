package data

import (
	"context"
	"github.com/google/uuid"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateProject(db Querier, project *domain.Project) (*domain.Project, error) {
	var createdProject domain.Project
	query := `INSERT INTO projects (user_id, name, description)
		VALUES ($1, $2, $3) RETURNING *`
	err := db.GetContext(context.Background(), &createdProject, query, project.UserID, project.Name, project.Description)
	if err != nil {
		return nil, err
	}
	return &createdProject, nil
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