package main

import (
	"bufio"
	"fmt"
	"net"
	"time"
)

func atender(c net.Conn) {
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second)) // que nadie se quede colgado
	nombre, err := bufio.NewReader(c).ReadString('\n')
	if err != nil {
		return
	}
	fmt.Fprintf(c, "Hola, %s", nombre)
}

func main() {
	puerta, err := net.Listen("tcp", "127.0.0.1:0") // 0: el puerto libre que sea
	if err != nil {
		fmt.Println(err)
		return
	}
	defer puerta.Close()
	go func() {
		for {
			c, err := puerta.Accept()
			if err != nil {
				return // puerta cerrada
			}
			go atender(c)
		}
	}()

	c, err := net.Dial("tcp", puerta.Addr().String())
	if err != nil {
		fmt.Println(err)
		return
	}
	defer c.Close()
	fmt.Fprintln(c, "Ana")
	respuesta, _ := bufio.NewReader(c).ReadString('\n')
	fmt.Print(respuesta)
}
