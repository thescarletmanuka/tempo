package data

import (
	"context"
	"github.com/google/uuid"
	"github.com/thescarletmanuka/tempo/internal/domain"
)

func CreateUser(db Querier, user *domain.User) error {
	query := "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id"
	return db.QueryRowxContext(context.Background(), query, user.Email, user.PasswordHash).Scan(&user.ID)
}

func GetUserByEmail(db Querier, email string) (*domain.User, error) {
	user := &domain.User{}
	err := db.GetContext(context.Background(), user, "SELECT * FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByID(db Querier, id uuid.UUID) (*domain.User, error) {
	user := &domain.User{}
	err := db.GetContext(context.Background(), user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
