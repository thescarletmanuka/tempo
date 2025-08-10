package main

import (
	"fmt"
	"net/http"

	"github.com/thescarletmanuka/tempo/internal/api/spec"

	"github.com/go-chi/chi/v5"
)

// apiController implements the generated ServerInterface.
type apiController struct{}

// Ensure that apiController implements the ServerInterface at compile time.
var _ spec.ServerInterface = (*apiController)(nil)

func main() {
	controller := &apiController{}

	// Create a new Chi router.
	r := chi.NewRouter()

	// Use the generated handler, which mounts the routes on the router.
	h := spec.Handler(controller)
	r.Mount("/", h)

	// Add a simple health check endpoint.
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	// Start the server.
	fmt.Println("Server listening on port 8080")
	http.ListenAndServe(":8080", r)
}
