package main

import (
	"fmt"
	"io"
	"strings"
    "net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	go func() {
		defer f.Close()
		defer close(ch)
		buf := make([]byte, 8)
		currentLine := ""
		for {
			n, err := f.Read(buf)
			if n == 0 && err != nil {
				break
			}
			segment := string(buf[:n])
			parts := strings.Split(segment, "\n")
			for j := 0; j < len(parts)-1; j++ {
				ch <- currentLine + parts[j]
				currentLine = ""
			}
			currentLine += parts[len(parts)-1]
			if err == io.EOF {
				break
			}
		}
		if currentLine != "" {
			ch <- currentLine
		}
	}()
	return ch
}

func main() {
	f, _ := net.Listen("tcp", ":42069")
    for {
        conn, _ := f.Accept()
        fmt.Printf("Accepted connection from %s\n", conn.RemoteAddr().String())
        for line := range getLinesChannel(conn) {
            fmt.Println(line)
        }
        conn.Close()
        fmt.Printf("Closed connection from %s\n", conn.RemoteAddr().String())
    }
}
