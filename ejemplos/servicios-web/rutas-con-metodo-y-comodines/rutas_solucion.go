package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saludo/{nombre}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Hola, ", r.PathValue("nombre"))
	})
	mux.HandleFunc("DELETE /saludo/{nombre}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	return mux
}

func main() {
	h := rutas()
	for _, m := range []string{"GET", "DELETE", "POST"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(m, "/saludo/Ana", nil))
		fmt.Println(m, w.Code)
		if m == "GET" {
			fmt.Println(w.Body)
		}
	}
}
