// Встроенный контент веб-интерфейса
package web

import "embed"

//go:embed static/exelpa.html
var IndexHTML embed.FS
