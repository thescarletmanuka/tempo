package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	outboxlib "github.com/oagudo/outbox" // MBR - need better naming
	"github.com/oapi-codegen/runtime/types"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
	"github.com/thescarletmanuka/tempo/internal/data"
	"github.com/thescarletmanuka/tempo/internal/domain"
	"github.com/thescarletmanuka/tempo/internal/outbox"
	"golang.org/x/crypto/bcrypt"
)

// TODO: move to config
var jwtSecret = []byte("secret")

// ApiHandlers implements the strict server interface
type ApiHandlers struct {
	// You can add any dependencies here, e.g. a database connection
	DB     *data.DB
	Outbox *outbox.Outbox // Added this line
}

func NewApiHandlers(db *data.DB, outboxService *outbox.Outbox) *ApiHandlers { // Modified signature
	return &ApiHandlers{
		DB:     db,
		Outbox: outboxService, // Added this line
	}
}

func getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	ginCtx, ok := ctx.(*gin.Context)
	if !ok {
		return uuid.Nil, errors.New("invalid context")
	}

	userID, exists := ginCtx.Get("user_id")
	if !exists {
		return uuid.Nil, errors.New("user_id not found in context")
	}

	return userID.(uuid.UUID), nil
}

// Unauthorized response
type PostAuthLogin401JSONResponse struct {
	Message string `json:"message"`
}

func (r PostAuthLogin401JSONResponse) VisitPostAuthLoginResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusUnauthorized)
	return nil
}

// PostAuthLogin implements spec.StrictServerInterface.
func (h *ApiHandlers) PostAuthLogin(ctx context.Context, request spec.PostAuthLoginRequestObject) (spec.PostAuthLoginResponseObject, error) {
	user, err := data.GetUserByEmail(h.DB.DB, string(request.Body.Email))
	if err != nil {
		return PostAuthLogin401JSONResponse{Message: "invalid credentials"}, nil
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Body.Password)); err != nil {
		return PostAuthLogin401JSONResponse{Message: "invalid credentials"}, nil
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

// Conflict response
type PostAuthRegister409JSONResponse struct {
	Message string `json:"message"`
}

func (r PostAuthRegister409JSONResponse) VisitPostAuthRegisterResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusConflict)
	return nil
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

	err = h.DB.WithTx(ctx, func(tx *sqlx.Tx) error {
		return data.CreateUser(tx, user)
	})
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			// MBR - this is 'proper', but is it wise?  leaks data on users
			return PostAuthRegister409JSONResponse{Message: "user with this email already exists"}, nil
		}
		return nil, err
	}

	return spec.PostAuthRegister201JSONResponse{
		Id:    user.ID,
		Email: types.Email(user.Email),
	}, nil
}

// GetProjects implements spec.StrictServerInterface.
func (h *ApiHandlers) GetProjects(ctx context.Context, request spec.GetProjectsRequestObject) (spec.GetProjectsResponseObject, error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	projects, err := data.GetProjectsByUserID(h.DB.DB, userID)
	if err != nil {
		return nil, err
	}

	var response spec.GetProjects200JSONResponse
	for _, p := range projects {
		response = append(response, spec.Project{
			Id:          p.ID,
			UserId:      p.UserID,
			Name:        p.Name,
			Description: &p.Description,
			UpdatedAt:   &p.UpdatedAt,
		})
	}

	return response, nil
}

// PostProjects implements spec.StrictServerInterface.
func (h *ApiHandlers) PostProjects(ctx context.Context, request spec.PostProjectsRequestObject) (spec.PostProjectsResponseObject, error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	var description string
	if request.Body.Description != nil {
		description = *request.Body.Description
	}

	project := &domain.Project{
		ID:          uuid.New(),
		UserID:      userID,
		Name:        request.Body.Name,
		Description: description,
	}

	now := time.Now().UTC()
	// wow - this is an unfriendly generated type!
	event := ProjectCreatedEventMessage{
		Payload: ProjectCreatedEventPayloadSchema{
			EventType: ProjectCreatedChannelPath, // MBR - should really differentiate between channel path and event type, but not sure how to set in the spec
			Timestamp: now,
			Data:      DataPropertyFromAllOfFromProjectCreatedEventPayloadSchema{Id: project.ID.String()},
		}}
	entityAsJSON, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	msgMetadata := map[string]string{
		"channel": ProjectCreatedChannelPath,
	}
	msgMetadataAsJSON, err := json.Marshal(msgMetadata)
	if err != nil {
		return nil, err
	}

	msg := outboxlib.NewMessage(entityAsJSON, outboxlib.WithCreatedAt(now), outboxlib.WithMetadata(msgMetadataAsJSON))

	err = h.Outbox.Writer.Write(ctx, msg, data.CreateProjectFunc(project))
	if err != nil {
		return nil, err
	}

	return spec.PostProjects201JSONResponse{
		Id:          project.ID,
		UserId:      project.UserID,
		Name:        project.Name,
		Description: &project.Description,
		UpdatedAt:   &project.UpdatedAt,
	}, nil
}

// Forbidden response // MBR - this feels like it was not done the right way!
type ForbiddenResponse struct {
	Message string `json:"message"`
}

func (r ForbiddenResponse) VisitGetProjectsProjectIdEntriesResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusForbidden)
	return nil
}

func (r ForbiddenResponse) VisitPostProjectsProjectIdEntriesResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusForbidden)
	return nil
}

type BadRequestResponse struct {
	Message string `json:"message"`
}

func (r BadRequestResponse) VisitPostProjectsProjectIdEntriesResponse(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusBadRequest)
	return nil
}

// GetProjectsProjectIdEntries implements spec.StrictServerInterface.
func (h *ApiHandlers) GetProjectsProjectIdEntries(ctx context.Context, request spec.GetProjectsProjectIdEntriesRequestObject) (spec.GetProjectsProjectIdEntriesResponseObject, error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	belongs, err := data.ProjectBelongsToUser(h.DB.DB, request.ProjectId, userID)
	if err != nil {
		return nil, err
	}
	if !belongs {
		return ForbiddenResponse{Message: "project does not belong to user"}, nil
	}

	timeEntries, err := data.GetTimeEntriesByProjectID(h.DB.DB, request.ProjectId)
	if err != nil {
		return nil, err
	}

	var response spec.GetProjectsProjectIdEntries200JSONResponse
	for _, te := range timeEntries {
		response = append(response, spec.TimeEntry{
			Id:        te.ID,
			ProjectId: te.ProjectID,
			StartTime: te.StartTime,
			EndTime:   te.EndTime,
			Notes:     &te.Notes,
		})
	}

	return response, nil
}

// PostProjectsProjectIdEntries implements spec.StrictServerInterface.
func (h *ApiHandlers) PostProjectsProjectIdEntries(ctx context.Context, request spec.PostProjectsProjectIdEntriesRequestObject) (spec.PostProjectsProjectIdEntriesResponseObject, error) {
	// validation
	if request.Body.EndTime.Before(request.Body.StartTime) {
		return BadRequestResponse{Message: "end time cannot be before start time"}, nil
	}

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	belongs, err := data.ProjectBelongsToUser(h.DB.DB, request.ProjectId, userID)
	if err != nil {
		return nil, err
	}
	if !belongs {
		return ForbiddenResponse{Message: "project does not belong to user"}, nil
	}

	var notes string
	if request.Body.Notes != nil {
		notes = *request.Body.Notes
	}

	timeEntry := &domain.TimeEntry{
		ID:        uuid.New(),
		ProjectID: request.ProjectId,
		StartTime: request.Body.StartTime,
		EndTime:   request.Body.EndTime,
		Notes:     notes,
	}

	now := time.Now().UTC()
	// wow - this is an unfriendly generated type!
	event := TimeEntryCreatedEventMessage{
		Payload: TimeEntryCreatedEventPayloadSchema{
			EventType: TimeEntryCreatedChannelPath,
			Timestamp: now,
			Data:      DataPropertyFromAllOfFromTimeEntryCreatedEventPayloadSchema{Id: timeEntry.ID.String()},
		}}
	entityAsJSON, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	msgMetadata := map[string]string{
		"channel": TimeEntryCreatedChannelPath,
	}
	msgMetadataAsJSON, err := json.Marshal(msgMetadata)
	if err != nil {
		return nil, err
	}

	msg := outboxlib.NewMessage(entityAsJSON, outboxlib.WithCreatedAt(now), outboxlib.WithMetadata(msgMetadataAsJSON))

	err = h.Outbox.Writer.Write(ctx, msg, data.CreateTimeEntryFunc(timeEntry))
	if err != nil {
		return nil, err
	}

	return spec.PostProjectsProjectIdEntries201JSONResponse{
		Id:        timeEntry.ID,
		ProjectId: timeEntry.ProjectID,
		StartTime: timeEntry.StartTime,
		EndTime:   timeEntry.EndTime,
		Notes:     &timeEntry.Notes,
	}, nil
}
