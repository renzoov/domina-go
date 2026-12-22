package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /saludo/{nombre}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"texto": "Hola, " + r.PathValue("nombre")})
	})
	return mux
}

func TestSaludo(t *testing.T) {
	w := httptest.NewRecorder()
	rutas().ServeHTTP(w, httptest.NewRequest("GET", "/saludo/Ana", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("código = %d", w.Code)
	}
	var got struct{ Texto string }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Texto != "Hola, Ana" {
		t.Errorf("texto = %q", got.Texto)
	}
}
