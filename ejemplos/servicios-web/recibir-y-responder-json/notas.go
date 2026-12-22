package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Nota struct {
	ID    int    `json:"id"`
	Texto string `json:"texto"`
}

func responder(w http.ResponseWriter, codigo int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("no se pudo responder", "error", err)
	}
}

func crear(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB como mucho
	var n Nota
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		responder(w, http.StatusBadRequest, map[string]string{"error": "JSON no válido"})
		return
	}
	n.ID = 1
	responder(w, http.StatusCreated, n)
}

func main() {
	w := httptest.NewRecorder()
	crear(w, httptest.NewRequest("POST", "/notas", strings.NewReader(`{"texto":"pan"}`)))
	fmt.Print(w.Code, " ", w.Body)
}
