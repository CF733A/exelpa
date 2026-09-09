package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"exelpa-v2/internal/run"
)

// newRouter собирает маршруты веб-интерфейса
func newRouter(app *run.App) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", handleIndex)

	fileServer := http.FileServer(http.Dir(staticDir))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	r.Route("/api", func(r chi.Router) {
		r.Route("/groups", func(r chi.Router) {
			r.Get("/", handleGroupsList(app))
			r.Post("/", handleGroupsCreate(app))
			r.Put("/{id}", handleGroupsUpdate(app))
			r.Delete("/{id}", handleGroupsDelete(app))
		})

		r.Route("/companies", func(r chi.Router) {
			r.Get("/", handleCompaniesList(app))
			r.Post("/", handleCompaniesCreate(app))
			r.Put("/{id}", handleCompaniesUpdate(app))
			r.Delete("/{id}", handleCompaniesDelete(app))
		})

		r.Route("/banks", func(r chi.Router) {
			r.Get("/", handleBanksList(app))
			r.Post("/", handleBanksCreate(app))
			r.Put("/{id}", handleBanksUpdate(app))
			r.Delete("/{id}", handleBanksDelete(app))
		})

		r.NotFound(handleAPINotFound)
		r.MethodNotAllowed(handleAPINotFound)
	})

	return r
}

func handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	writeJSONError(w, http.StatusNotFound, "not found")
}
