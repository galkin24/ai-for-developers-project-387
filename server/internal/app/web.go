package app

import (
	"io/fs"
	"net/http"
	"path"
	"strings"
)

// spaIndex — входная страница собранного фронтенда.
const spaIndex = "index.html"

// spaHandler отдаёт файлы собранного фронтенда, а пути, которых среди файлов нет,
// — index.html: маршруты Vue Router (/book/{slug}, /admin…) открываются по прямой ссылке.
// Отсутствующий файл с расширением (устаревший ассет после деплоя) — 404: маршруты SPA без точек.
func spaHandler(web fs.FS) http.Handler {
	files := http.FileServerFS(web)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" || isFile(web, name) || path.Ext(name) != "" {
			files.ServeHTTP(w, r)
			return
		}
		http.ServeFileFS(w, r, web, spaIndex)
	})
}

func isFile(web fs.FS, name string) bool {
	info, err := fs.Stat(web, name)
	return err == nil && !info.IsDir()
}
