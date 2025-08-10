package api

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/oapi-codegen/runtime/types"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
	"github.com/thescarletmanuka/tempo/internal/data"
	"github.com/thescarletmanuka/tempo/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

// TODO: move to config
var jwtSecret = []byte("secret")

// ApiHandlers implements the strict server interface
type ApiHandlers struct {
	// You can add any dependencies here, e.g. a database connection
	DB *data.DB
}

func NewApiHandlers(db *data.DB) *ApiHandlers {
	return &ApiHandlers{
		DB: db,
	}
}

// PostAuthLogin implements spec.StrictServerInterface.
func (h *ApiHandlers) PostAuthLogin(ctx context.Context, request spec.PostAuthLoginRequestObject) (spec.PostAuthLoginResponseObject, error) {
	user, err := data.GetUserByEmail(h.DB.DB, string(request.Body.Email))
	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Body.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   user.ID.String(),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return nil, err
	}

	return spec.PostAuthLogin200JSONResponse{
		Token: tokenString,
	}, nil
}

// PostAuthRegister implements spec.StrictServerInterface.
func (h *ApiHandlers) PostAuthRegister(ctx context.Context, request spec.PostAuthRegisterRequestObject) (spec.PostAuthRegisterResponseObject, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Body.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        string(request.Body.Email),
		PasswordHash: string(hashedPassword),
	}

	if err := data.CreateUser(h.DB.DB, user); err != nil {
		return nil, err
	}

	return spec.PostAuthRegister201JSONResponse{
		Id:    user.ID,
		Email: types.Email(user.Email),
	}, nil
}

// GetProjects implements spec.StrictServerInterface.
func (h *ApiHandlers) GetProjects(ctx context.Context, request spec.GetProjectsRequestObject) (spec.GetProjectsResponseObject, error) {
	return nil, errors.New("not implemented")
}

// PostProjects implements spec.StrictServerInterface.
func (h *ApiHandlers) PostProjects(ctx context.Context, request spec.PostProjectsRequestObject) (spec.PostProjectsResponseObject, error) {
	return nil, errors.New("not implemented")
}

// GetProjectsProjectIdEntries implements spec.StrictServerInterface.
func (h *ApiHandlers) GetProjectsProjectIdEntries(ctx context.Context, request spec.GetProjectsProjectIdEntriesRequestObject) (spec.GetProjectsProjectIdEntriesResponseObject, error) {
	return nil, errors.New("not implemented")
}

// PostProjectsProjectIdEntries implements spec.StrictServerInterface.
func (h *ApiHandlers) PostProjectsProjectIdEntries(ctx context.Context, request spec.PostProjectsProjectIdEntriesRequestObject) (spec.PostProjectsProjectIdEntriesResponseObject, error) {
	return nil, errors.New("not implemented")
}
