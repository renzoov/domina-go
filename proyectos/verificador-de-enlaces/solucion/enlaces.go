package main

import (
	"io"
	"net/url"

	"golang.org/x/net/html"
)

// Enlaces da las direcciones de los <a href> de una página, completas, sin # y sin repetir.
// La base es la dirección de la página: con ella se completan las que van a medias, como «/precios».
func Enlaces(pagina io.Reader, base *url.URL) ([]string, error) {
	var enlaces []string
	vistos := map[string]bool{}
	trozos := html.NewTokenizer(pagina)
	for {
		switch trozos.Next() {
		case html.ErrorToken:
			if err := trozos.Err(); err != io.EOF {
				return nil, err
			}
			return enlaces, nil
		case html.StartTagToken:
			etiqueta := trozos.Token()
			if etiqueta.Data != "a" {
				continue
			}
			for _, atributo := range etiqueta.Attr {
				if atributo.Key != "href" {
					continue
				}
				dir, err := base.Parse(atributo.Val)
				if err != nil || dir.Scheme != "http" && dir.Scheme != "https" {
					continue // mailto:, tel: y direcciones mal escritas
				}
				dir.Fragment = ""
				dir.RawQuery = dir.Query().Encode() // tildes y espacios, como los manda un navegador
				if s := dir.String(); !vistos[s] {
					vistos[s] = true
					enlaces = append(enlaces, s)
				}
			}
		}
	}
}
