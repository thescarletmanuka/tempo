package data

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateProject(db *sqlx.DB, project *domain.Project) error {
	_, err := db.NamedExec(`INSERT INTO projects (user_id, name, description) 
		VALUES (:user_id, :name, :description)`, project)
	return err
}

func GetProjectsByUserID(db *sqlx.DB, userID uuid.UUID) ([]domain.Project, error) {
	var projects []domain.Project
	err := db.Select(&projects, "SELECT * FROM projects WHERE user_id = $1", userID)
	if err != nil {
		return nil, err
	}
	return projects, nil
}
