package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	middleware "github.com/oapi-codegen/gin-middleware"
	"github.com/thescarletmanuka/tempo/internal/api"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
	"github.com/thescarletmanuka/tempo/internal/data"
)

func main() {
	// Connect to the database.
	db, err := data.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create the API handlers.
	handlers := api.NewApiHandlers(data.NewDB(db))

	// Create a new Gin router.
	router := gin.Default()

	// Load the OpenAPI spec
	swagger, err := spec.GetSwagger()
	if err != nil {
		log.Fatalf("Error loading swagger spec: %s", err)
	}

	// Add the validation middleware
	router.Use(middleware.OapiRequestValidator(swagger))

	strictHandler := spec.NewStrictHandler(handlers, nil)
	wrapper := &spec.ServerInterfaceWrapper{Handler: strictHandler}

	// Unauthenticated routes
	router.POST("/auth/login", wrapper.PostAuthLogin)
	router.POST("/auth/register", wrapper.PostAuthRegister)

	// Authenticated routes
	authGroup := router.Group("/")
	authGroup.Use(api.AuthMiddleware())
	authGroup.GET("/projects", wrapper.GetProjects)
	authGroup.POST("/projects", wrapper.PostProjects)
	authGroup.GET("/projects/:projectId/entries", wrapper.GetProjectsProjectIdEntries)
	authGroup.POST("/projects/:projectId/entries", wrapper.PostProjectsProjectIdEntries)

	// Add a simple health check endpoint.
	router.GET("/health", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// Start the server.
	fmt.Println("Server listening on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
