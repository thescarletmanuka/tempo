package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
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

	// Create a strict server handler.
	strictHandler := spec.NewStrictHandler(handlers, nil)

	// Register the handlers with the router.
	spec.RegisterHandlers(router, strictHandler)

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
