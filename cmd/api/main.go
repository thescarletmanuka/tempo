package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/thescarletmanuka/tempo/internal/api"
	"github.com/thescarletmanuka/tempo/internal/api/spec"
	"github.com/thescarletmanuka/tempo/internal/data"
	"github.com/thescarletmanuka/tempo/internal/outbox"

	outboxlib "github.com/oagudo/outbox" // MBR - need better naming
)

func main() {
	// Connect to the database.
	db, err := data.ConnectDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Create the Outbox services
	outboxService := outbox.NewOutbox(db.DB) // Pass *sql.DB from sqlx.DB
	reader := outboxlib.NewReader(
		outboxlib.NewDBContext(db.DB, outboxlib.SQLDialectPostgres),
		&outbox.Publisher{},
	) // Create a reader with the same DBContext
	reader.Start()
	defer reader.Stop(context.Background())

	// Create a new Gin router.
	router := gin.Default()
	// Add a simple health check endpoint.
	router.GET("/health", func(c *gin.Context) {
		// MBR - ideally actually check database connection or other services
		c.String(http.StatusOK, "OK")
	})

	// Create the API handlers.
	handlers := api.NewApiHandlers(data.NewDB(db), outboxService) // Pass outboxService
	oapiGroup := router.Group("/")

	// // Add the validation middleware
	// swagger, err := spec.GetSwagger()
	// if err != nil {
	// 	log.Fatalf("Error loading swagger spec: %s", err)
	// }
	// // MBR - note this blocks /health, which doesn't feel right to add to the spec
	// // MBR - also it needs security check setup.  Best to skip for now.
	// // MBR - turns out it is from v1 generation.  Not sure if there is a v2 version.
	// oapiGroup.Use(middleware.OapiRequestValidator(swagger))

	strictHandler := spec.NewStrictHandler(handlers, nil)
	wrapper := &spec.ServerInterfaceWrapper{Handler: strictHandler}

	// Unauthenticated routes
	router.POST("/auth/login", wrapper.PostAuthLogin)
	router.POST("/auth/register", wrapper.PostAuthRegister)

	// Authenticated routes
	authGroup := oapiGroup.Group("/")
	authGroup.Use(api.AuthMiddleware())
	authGroup.GET("/projects", wrapper.GetProjects)
	authGroup.POST("/projects", wrapper.PostProjects)
	authGroup.GET("/projects/:projectId/entries", wrapper.GetProjectsProjectIdEntries)
	authGroup.POST("/projects/:projectId/entries", wrapper.PostProjectsProjectIdEntries)

	// Start the server.
	fmt.Println("Server listening on port 8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
