package main

import (
	"fmt"
	"net/http"

	"github.com/thescarletmanuka/tempo/internal/api/spec"

	"github.com/go-chi/chi/v5"
	"github.com/oapi-codegen/runtime/types"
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

// Here we will implement the methods of the ServerInterface.
// For now, they will just return a 501 Not Implemented error.

func (s *apiController) GetProjects(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *apiController) PostProjects(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *apiController) GetProjectsProjectIdEntries(w http.ResponseWriter, r *http.Request, projectId types.UUID) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *apiController) PostProjectsProjectIdEntries(w http.ResponseWriter, r *http.Request, projectId types.UUID) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *apiController) PostAuthLogin(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}

func (s *apiController) PostAuthRegister(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "Not Implemented", http.StatusNotImplemented)
}
