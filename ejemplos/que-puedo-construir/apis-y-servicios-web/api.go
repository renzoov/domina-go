package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func rutas(enlaces map[string]string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{corto}", func(w http.ResponseWriter, r *http.Request) {
		destino, ok := enlaces[r.PathValue("corto")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, destino, http.StatusFound)
	})
	return mux
}

func main() {
	h := rutas(map[string]string{"go": "https://go.dev"})
	for _, ruta := range []string{"/go", "/nada"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", ruta, nil))
		fmt.Println(ruta, w.Code, w.Header().Get("Location"))
	}
}
