package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func recuperar(sigue http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				fmt.Println("panic:", v) // en la vida real, slog.Error
				http.Error(w, "algo falló", http.StatusInternalServerError)
			}
		}()
		sigue.ServeHTTP(w, r)
	})
}

func main() {
	rota := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("ay") })
	w := httptest.NewRecorder()
	recuperar(rota).ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	fmt.Println(w.Code)
}
