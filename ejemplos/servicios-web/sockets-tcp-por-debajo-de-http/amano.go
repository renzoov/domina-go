package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
)

func main() {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "hola")
	}))
	defer s.Close()
	c, err := net.Dial("tcp", s.Listener.Addr().String())
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.Close()
	fmt.Fprint(c, "GET / HTTP/1.1\r\nHost: ejemplo\r\nConnection: close\r\n\r\n")
	primera, _ := bufio.NewReader(c).ReadString('\n')
	fmt.Print(primera)
}
