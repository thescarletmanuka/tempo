package data

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateProject(db *sqlx.DB, project *domain.Project) (*domain.Project, error) {
	var createdProject domain.Project
	query := `INSERT INTO projects (user_id, name, description)
		VALUES ($1, $2, $3) RETURNING *`
	err := db.Get(&createdProject, query, project.UserID, project.Name, project.Description)
	if err != nil {
		return nil, err
	}
	return &createdProject, nil
}

func GetProjectsByUserID(db *sqlx.DB, userID uuid.UUID) ([]domain.Project, error) {
	var projects []domain.Project
	err := db.Select(&projects, "SELECT * FROM projects WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return projects, nil
}

func ProjectBelongsToUser(db *sqlx.DB, projectID, userID uuid.UUID) (bool, error) {
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM projects WHERE id = $1 AND user_id = $2", projectID, userID)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}