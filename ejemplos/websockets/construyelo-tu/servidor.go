package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
)

func aceptar(clave string) string {
	h := sha1.Sum([]byte(clave + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(h[:])
}

func leer(r io.Reader) (string, error) {
	var cab [6]byte // tipo, largo y máscara
	if _, err := io.ReadFull(r, cab[:]); err != nil {
		return "", err
	}
	datos := make([]byte, cab[1]&0x7f) // solo mensajes de menos de 126 bytes
	if _, err := io.ReadFull(r, datos); err != nil {
		return "", err
	}
	for i := range datos {
		datos[i] ^= cab[2+i%4]
	}
	return string(datos), nil
}

func eco(w http.ResponseWriter, r *http.Request) {
	conn, buf, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "no se puede", http.StatusInternalServerError)
		return
	}
	defer conn.Close() // ahora es cosa mía
	fmt.Fprintf(buf, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
		aceptar(r.Header.Get("Sec-WebSocket-Key")))
	buf.Flush()
	for {
		texto, err := leer(buf)
		if err != nil {
			return // se fue
		}
		resp := "eco: " + texto
		buf.Write([]byte{0x81, byte(len(resp))}) // texto y largo, sin máscara
		buf.WriteString(resp)
		buf.Flush()
	}
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(eco))
	defer s.Close()

	// Hacemos de navegador, también a mano
	c, err := net.Dial("tcp", s.Listener.Addr().String())
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.Close()
	fmt.Fprint(c, "GET / HTTP/1.1\r\nHost: x\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
	r := bufio.NewReader(c)
	resp, err := http.ReadResponse(r, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(resp.Status)

	c.Write([]byte{0x81, 0x85, 0x37, 0xfa, 0x21, 0x3d, 0x7f, 0x9f, 0x4d, 0x51, 0x58})
	var cab [2]byte
	io.ReadFull(r, cab[:])
	texto := make([]byte, cab[1])
	io.ReadFull(r, texto)
	fmt.Println(string(texto))
}
