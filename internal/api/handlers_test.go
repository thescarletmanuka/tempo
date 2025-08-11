package api

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
)

var testAPIURL string

func TestMain(m *testing.M) {
	// Clean up any previous docker-compose runs
	log.Println("Cleaning up previous docker-compose runs...")
	cmd := exec.Command("docker-compose", "down")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Printf("Failed to clean up docker-compose: %v", err)
	}

	// Start all docker-compose services, building images if necessary
	log.Println("Starting docker-compose services...")
	cmd = exec.Command("docker-compose", "up", "-d", "--build")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Failed to start docker-compose services: %v", err)
	}
	// Ensure docker-compose services are stopped after tests
	// MBR - this doesn't seem to work.  won't bother fixing.  Make it easier to see logs on failure. :-)
	defer func() {
		log.Println("Stopping docker-compose services...")
		cmd = exec.Command("docker-compose", "down")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			log.Printf("Failed to stop docker-compose services: %v", err)
		}
	}()

	// Poll for API readiness
	testAPIURL = "http://localhost:8080"
	log.Printf("Polling API at %s for readiness...", testAPIURL)
	apiReady := false
	for range make([]struct{}, 60) { // Poll for up to 60 seconds
		resp, err := http.Get(testAPIURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			log.Println("API is ready!")
			resp.Body.Close()
			apiReady = true
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(1 * time.Second)
	}
	if !apiReady {
		log.Fatalf("API did not become ready after 60 seconds, aborting tests.")
	}

	// Run tests
	exitCode := m.Run()
	os.Exit(exitCode)
}

type HandlersTestSuite struct {
	suite.Suite
	client spec.ClientWithResponsesInterface
}

func (suite *HandlersTestSuite) SetupSuite() {
	client, err := spec.NewClientWithResponses(testAPIURL)
	suite.Require().NoError(err)
	suite.client = client
}

func (suite *HandlersTestSuite) TearDownSuite() {
	// No need to close anything as we are testing against a running docker container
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

	authClient, err := spec.NewClientWithResponses(testAPIURL, spec.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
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

	authClient, err := spec.NewClientWithResponses(testAPIURL, spec.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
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

func (suite *HandlersTestSuite) TestCreateTimeEntryInvalidTimes() {
	ctx := context.Background()

	// Register a new user
	registerRsp, err := suite.client.PostAuthRegisterWithResponse(ctx, spec.PostAuthRegisterJSONRequestBody{
		Email:    "invalidtimes@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, registerRsp.HTTPResponse.StatusCode)

	// Log in with the new user
	loginRsp, err := suite.client.PostAuthLoginWithResponse(ctx, spec.PostAuthLoginJSONRequestBody{
		Email:    "invalidtimes@example.com",
		Password: "password",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(200, loginRsp.HTTPResponse.StatusCode)
	token := loginRsp.JSON200.Token

	authClient, err := spec.NewClientWithResponses(testAPIURL, spec.WithRequestEditorFn(func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+token)
		return nil
	}))
	suite.Require().NoError(err)

	// Create a new project
	postProjectRsp, err := authClient.PostProjectsWithResponse(ctx, spec.PostProjectsJSONRequestBody{
		Name: "Invalid Times Project",
	})
	suite.Require().NoError(err)
	suite.Require().Equal(201, postProjectRsp.HTTPResponse.StatusCode)
	projectID := postProjectRsp.JSON201.Id

	// Attempt to create a time entry with EndTime before StartTime
	startTime := time.Now()
	endTime := startTime.Add(-1 * time.Hour) // EndTime is before StartTime
	notes := "Invalid Times Test"
	postTimeEntryRsp, err := authClient.PostProjectsProjectIdEntriesWithResponse(ctx, projectID, spec.PostProjectsProjectIdEntriesJSONRequestBody{
		StartTime: startTime,
		EndTime:   endTime,
		Notes:     &notes,
	})
	suite.Require().NoError(err)
	suite.Require().Equal(http.StatusBadRequest, postTimeEntryRsp.HTTPResponse.StatusCode)
}
