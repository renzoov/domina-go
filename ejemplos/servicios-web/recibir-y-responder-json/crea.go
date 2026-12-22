package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Nota struct {
	Texto string `json:"texto"`
}

func crear(w http.ResponseWriter, r *http.Request) {
	var n Nota
	if err := json.NewDecoder(r.Body).Decode(&n); err != nil {
		http.Error(w, "JSON no válido", http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func main() {
	for _, cuerpo := range []string{`{"texto":"hola"}`, `{"texto":`} {
		w := httptest.NewRecorder()
		crear(w, httptest.NewRequest("POST", "/notas", strings.NewReader(cuerpo)))
		fmt.Print(w.Code, " ")
	}
}
