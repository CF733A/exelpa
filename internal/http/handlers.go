package http

import (
	"net/http"

	"exelpa-v2/internal/web"
)

// handleIndex отдаёт встроенную в бинарник страницу веб-интерфейса
func handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, web.StaticFiles, "static/index.html")
}
