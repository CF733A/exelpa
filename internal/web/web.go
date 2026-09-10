// Встроенный контент веб-интерфейса
package web

import "embed"

//go:embed static/index.html static/style.css static/main.js
var StaticFiles embed.FS
