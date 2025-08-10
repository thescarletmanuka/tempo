package api

import (
	"context"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/stretchr/testify/suite"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
	"github.com/thescarletmanuka/tempo/internal/data"
)

func TestMain(m *testing.M) {
	os.Setenv("DATABASE_URL", "postgres://user:password@localhost:5432/tempo?sslmode=disable")

	// MBR - would be cleaner to start entire standard docker, but then have to wait for api to build every time

	// Start postgres
	cmd := exec.Command("docker-compose", "up", "-d", "postgres")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to start postgres: %v", err)
	}

	// Wait for postgres to be ready
	var db *sqlx.DB
	var err error
	for i := 0; i < 30; i++ {
		db, err = data.ConnectDB()
		if err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.Close() // Close the connection used for polling

	// Run migrations
	cmd = exec.Command("docker-compose", "run", "flyway")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Run tests
	exitCode := m.Run()

	// Stop docker-compose
	cmd = exec.Command("docker-compose", "down")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("Failed to stop docker-compose: %v", err)
	}

	os.Exit(exitCode)
}

type HandlersTestSuite struct {
	suite.Suite
	server *httptest.Server
	client spec.ClientWithResponsesInterface
}

func (suite *HandlersTestSuite) SetupSuite() {
	gin.SetMode(gin.TestMode)

	db, err := data.ConnectDB()
	suite.Require().NoError(err)

	handlers := NewApiHandlers(data.NewDB(db))
	strictHandler := spec.NewStrictHandler(handlers, nil)
	wrapper := &spec.ServerInterfaceWrapper{Handler: strictHandler}

	router := gin.Default()

	// MBR - another bad smell, caused by not running api as a separate container
	// Unauthenticated routes
	router.POST("/auth/login", wrapper.PostAuthLogin)
	router.POST("auth/register", wrapper.PostAuthRegister)

	// Authenticated routes
	authGroup := router.Group("/")
	authGroup.Use(AuthMiddleware())
	authGroup.GET("/projects", wrapper.GetProjects)
	authGroup.POST("/projects", wrapper.PostProjects)
	authGroup.GET("/projects/:projectId/entries", wrapper.GetProjectsProjectIdEntries)
	authGroup.POST("/projects/:projectId/entries", wrapper.PostProjectsProjectIdEntries)

	suite.server = httptest.NewServer(router)

	client, err := spec.NewClientWithResponses(suite.server.URL)
	suite.Require().NoError(err)
	suite.client = client
}

func (suite *HandlersTestSuite) TearDownSuite() {
	suite.server.Close()
}

func TestHandlersTestSuite(t *testing.T) {
	suite.Run(t, new(HandlersTestSuite))
}

func (suite *HandlersTestSuite) TestRegisterAndLogin() {
	ctx := context.Background()

	// Register a new user
	registerRsp, err := suite.client.PostAuthRegisterWithResponse(ctx, spec.PostAuthRegisterJSONRequestBody{
		Email:    "test@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, registerRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(registerRsp.JSON201)
	suite.Equal("test@example.com", string(registerRsp.JSON201.Email))

	// Try to register the same user again
	registerDupRsp, err := suite.client.PostAuthRegisterWithResponse(ctx, spec.PostAuthRegisterJSONRequestBody{
		Email:    "test@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().NotEqual(201, registerDupRsp.HTTPResponse.StatusCode) // MBR - should be 409 Conflict

	// Log in with the new user
	loginRsp, err := suite.client.PostAuthLoginWithResponse(ctx, spec.PostAuthLoginJSONRequestBody{
		Email:    "test@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(200, loginRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(loginRsp.JSON200)
	suite.NotEmpty(loginRsp.JSON200.Token)

	// Log in with the wrong password
	loginWrongRsp, err := suite.client.PostAuthLoginWithResponse(ctx, spec.PostAuthLoginJSONRequestBody{
		Email:    "test@example.com",
		Password: "wrongpassword",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(401, loginWrongRsp.HTTPResponse.StatusCode)
}

func (suite *HandlersTestSuite) TestProjects() {
	ctx := context.Background()

	// Register a new user
	registerRsp, err := suite.client.PostAuthRegisterWithResponse(ctx, spec.PostAuthRegisterJSONRequestBody{
		Email:    "projects@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, registerRsp.HTTPResponse.StatusCode)

	// Log in with the new user
	loginRsp, err := suite.client.PostAuthLoginWithResponse(ctx, spec.PostAuthLoginJSONRequestBody{
		Email:    "projects@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(200, loginRsp.HTTPResponse.StatusCode)
	token := loginRsp.JSON200.Token

	authClient, err := spec.NewClientWithResponses(suite.server.URL, spec.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+token)
		return nil
	}))
	suite.Require().NoError(err)

	// Create a new project
	projectName := "Test Project"
	projectDesc := "Test Description"
	postProjectRsp, err := authClient.PostProjectsWithResponse(ctx, spec.PostProjectsJSONRequestBody{
		Name:        projectName,
		Description: &projectDesc,
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, postProjectRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(postProjectRsp.JSON201)
	suite.Equal(projectName, postProjectRsp.JSON201.Name)

	// Get all projects
	getProjectsRsp, err := authClient.GetProjectsWithResponse(ctx)
	suite.Require().NoError(err)
	suite.Require().Equal(200, getProjectsRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(getProjectsRsp.JSON200)
	suite.Len(*getProjectsRsp.JSON200, 1)
	suite.Equal(projectName, (*getProjectsRsp.JSON200)[0].Name)
}

func (suite *HandlersTestSuite) TestTimeEntries() {
	ctx := context.Background()

	// Register a new user
	registerRsp, err := suite.client.PostAuthRegisterWithResponse(ctx, spec.PostAuthRegisterJSONRequestBody{
		Email:    "timeentries@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, registerRsp.HTTPResponse.StatusCode)

	// Log in with the new user
	loginRsp, err := suite.client.PostAuthLoginWithResponse(ctx, spec.PostAuthLoginJSONRequestBody{
		Email:    "timeentries@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(200, loginRsp.HTTPResponse.StatusCode)
	token := loginRsp.JSON200.Token

	authClient, err := spec.NewClientWithResponses(suite.server.URL, spec.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+token)
		return nil
	}))
	suite.Require().NoError(err)

	// Create a new project
	postProjectRsp, err := authClient.PostProjectsWithResponse(ctx, spec.PostProjectsJSONRequestBody{
		Name: "Time Entry Project",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, postProjectRsp.HTTPResponse.StatusCode)
	projectID := postProjectRsp.JSON201.Id

	// Create a new time entry
	startTime := time.Now()
	endTime := startTime.Add(1 * time.Hour)
	notes := "Test Notes"
	postTimeEntryRsp, err := authClient.PostProjectsProjectIdEntriesWithResponse(ctx, projectID, spec.PostProjectsProjectIdEntriesJSONRequestBody{
		StartTime: startTime,
		EndTime:   endTime,
		Notes:     &notes,
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, postTimeEntryRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(postTimeEntryRsp.JSON201)
	suite.Equal(notes, *postTimeEntryRsp.JSON201.Notes)

	// Get all time entries
	getTimeEntriesRsp, err := authClient.GetProjectsProjectIdEntriesWithResponse(ctx, projectID)
	suite.Require().NoError(err)
	suite.Require().Equal(200, getTimeEntriesRsp.HTTPResponse.StatusCode)
	suite.Require().NotNil(getTimeEntriesRsp.JSON200)
	suite.Len(*getTimeEntriesRsp.JSON200, 1)
	suite.Equal(notes, *(*getTimeEntriesRsp.JSON200)[0].Notes)
}
