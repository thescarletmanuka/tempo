package api

import (
	"context"
	"log"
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

	router := gin.Default()
	spec.RegisterHandlers(router, strictHandler)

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
	suite.Require().NotEqual(200, loginWrongRsp.HTTPResponse.StatusCode) // MBR - should be 401 Unauthorized
}
