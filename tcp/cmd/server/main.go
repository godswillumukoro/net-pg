package main

import (
	"context"
	"fmt"
	"net"
	"time"
	"os"
	"os/signal"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)
	defer cancel()

	ln, err := net.Listen("tcp", ":8000")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	// Wait for cancellation and close listener
	go func() {
		<-ctx.Done()

		fmt.Println("closing listener...")
		ln.Close()
	}()

	fmt.Println("server listening on :8000")

	for {
		conn, err := ln.Accept()
		if err != nil {
			select {
			case <-ctx.Done():
				return
			default:
				fmt.Println("accept:", err)
				continue
			}
		}

		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	fmt.Println("client connected successfully:", conn.RemoteAddr())

	conn.SetReadDeadline(
		time.Now().Add(30 * time.Second),
	)
	buf := make([]byte, 1024)

	n, err := conn.Read(buf)
	if err != nil {
		return
	}

	fmt.Println(string(buf[:n]))

	conn.Write([]byte("whatsup client"))
}
