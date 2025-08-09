package data

import (
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/thescarletmanuka/tempo/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(db *sqlx.DB, user *domain.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.PasswordHash), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Exec("INSERT INTO users (email, password_hash) VALUES ($1, $2)", user.Email, string(hashedPassword))
	return err
}

func GetUserByEmail(db *sqlx.DB, email string) (*domain.User, error) {
	user := &domain.User{}
	err := db.Get(user, "SELECT * FROM users WHERE email = $1", email)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func GetUserByID(db *sqlx.DB, id uuid.UUID) (*domain.User, error) {
	user := &domain.User{}
	err := db.Get(user, "SELECT * FROM users WHERE id = $1", id)
	if err != nil {
		return nil, err
	}
	return user, nil
}