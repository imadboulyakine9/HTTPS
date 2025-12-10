// To run this server, execute: go run ./cmd/tcplistener
package main

import (
	"fmt"
	"net"
)

func main() {
	f, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}
	defer f.Close()
	fmt.Println("Listening on :42069...")

	for {
		conn, err := f.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	fmt.Printf("Accepted connection from %s\n", conn.RemoteAddr().String())

	req, err := RequestFromReader(conn)
	if err != nil {
		fmt.Println("Error parsing request:", err)
		conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n\r\n"))
		return
	}

	fmt.Printf("Method: %s\n", req.RequestLine.Method)
	fmt.Printf("Path: %s\n", req.RequestLine.RequestTarget)
	fmt.Printf("Version: %s\n", req.RequestLine.HttpVersion)
	fmt.Printf("Headers: %+v\n", req.Headers)
	if len(req.Body) > 0 {
		fmt.Printf("Body: %s\n", string(req.Body))
	}

	// Send a response so the client knows we got it
	response := "HTTP/1.1 200 OK\r\n" +
		"Content-Type: text/plain\r\n" +
		"Content-Length: 13\r\n" +
		"\r\n" +
		"Hello Hacker!"

	conn.Write([]byte(response))
	fmt.Printf("Closed connection from %s\n", conn.RemoteAddr().String())
}
