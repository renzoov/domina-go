package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"unicode/utf8"
)

type Registro struct {
	Correo string `json:"correo"`
	Clave  string `json:"clave"`
}

func (r Registro) Validar() map[string]string {
	fallos := map[string]string{}
	if _, err := mail.ParseAddress(r.Correo); err != nil {
		fallos["correo"] = "no parece un correo"
	}
	if utf8.RuneCountInString(r.Clave) < 12 {
		fallos["clave"] = "mínimo 12 caracteres"
	}
	return fallos
}

func registrar(w http.ResponseWriter, r *http.Request) {
	var reg Registro
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, "JSON no válido", http.StatusBadRequest)
		return
	}
	if fallos := reg.Validar(); len(fallos) > 0 {
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(fallos)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func main() {
	w := httptest.NewRecorder()
	registrar(w, httptest.NewRequest("POST", "/", strings.NewReader(`{"correo":"hola","clave":"1234"}`)))
	fmt.Print(w.Code, " ", w.Body)
}
