package http

import (
	"io/fs"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"exelpa-v2/internal/run"
	"exelpa-v2/internal/web"
)

// newRouter собирает маршруты веб-интерфейса
func newRouter(app *run.App) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", handleIndex)

	staticFS, err := fs.Sub(web.StaticFiles, "static")
	if err != nil {
		log.Fatalf("http: embedded static files: %v", err)
	}
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServerFS(staticFS)))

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

		r.Route("/accounts", func(r chi.Router) {
			r.Get("/", handleAccountsList(app))
			r.Post("/", handleAccountsCreate(app))
			r.Put("/{id}", handleAccountsUpdate(app))
			r.Delete("/{id}", handleAccountsDelete(app))

			r.Route("/import", func(r chi.Router) {
				r.Post("/", handleAccountsImportStart(app))
				r.Post("/{session_id}/resolve", handleAccountsImportResolve(app))
			})
		})

		r.Get("/statements", handleStatementsList(app))

		r.NotFound(handleAPINotFound)
		r.MethodNotAllowed(handleAPINotFound)
	})

	return r
}

func handleAPINotFound(w http.ResponseWriter, r *http.Request) {
	writeJSONError(w, http.StatusNotFound, "not found")
}
