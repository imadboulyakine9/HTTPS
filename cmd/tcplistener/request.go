package main

import (
	"HTTPS/internal/headers"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode"
)

const (
	stateInitialized = iota
	stateDone
)

type Request struct {
	RequestLine RequestLine
	Headers     headers.Headers
	Body        []byte
	state       int // parser state: initialized, done
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

// parseRequestLine parses the request-line from data and returns bytes consumed.
// Returns (nil, 0, nil) if more data is needed.
func parseRequestLine(data []byte) (*RequestLine, int, error) {
	str := string(data)
	idx := strings.Index(str, "\r\n")
	if idx == -1 {
		return nil, 0, nil // need more data - this is the key!
	}
	line := str[:idx]
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, 0, errors.New("request-line must have 3 parts")
	}
	method := parts[0]
	for _, r := range method {
		if !unicode.IsUpper(r) {
			return nil, 0, errors.New("method must be uppercase letters")
		}
	}
	target := parts[1]
	version := parts[2]
	if !strings.HasPrefix(version, "HTTP/") {
		return nil, 0, errors.New("invalid HTTP version format")
	}
	if version != "HTTP/1.1" {
		return nil, 0, errors.New("unsupported HTTP version")
	}
	return &RequestLine{
		Method:        method,
		RequestTarget: target,
		HttpVersion:   "1.1",
	}, idx + 2, nil // +2 for \r\n
}

// parse parses the next chunk of data into the Request struct.
// Returns bytes consumed and any error encountered.
func (r *Request) parse(data []byte) (int, error) {
	if r.state == stateDone {
		return 0, nil
	}

	// Find end of headers (\r\n\r\n)
	str := string(data)
	hdrEnd := strings.Index(str, "\r\n\r\n")
	if hdrEnd == -1 {
		return 0, nil // need more data
	}

	headerPart := str[:hdrEnd]
	// Note: We don't slice bodyPart yet because we need to know the Content-Length first

	lines := strings.Split(headerPart, "\r\n")
	if len(lines) == 0 || len(lines[0]) == 0 {
		return 0, errors.New("empty request")
	}

	reqLine, _, err := parseRequestLine([]byte(lines[0] + "\r\n"))
	if err != nil {
		return 0, err
	}

	// Parse headers using the headers package
	parsedHeaders := headers.NewHeaders()
	headerData := []byte(strings.Join(lines[1:], "\r\n") + "\r\n\r\n")
	consumed := 0
	for {
		n, done, err := parsedHeaders.Parse(headerData[consumed:])
		if err != nil {
			return 0, err
		}
		consumed += n
		if done {
			break
		}
	}

	// Determine content length
	contentLength := 0
	if val, ok := parsedHeaders["content-length"]; ok {
		cl, err := strconv.Atoi(val)
		if err != nil {
			return 0, errors.New("invalid Content-Length")
		}
		contentLength = cl
	}

	// Check if we have enough data for the full body
	totalSize := hdrEnd + 4 + contentLength
	if len(data) < totalSize {
		return 0, nil // Need more data
	}

	r.RequestLine = *reqLine
	r.Headers = parsedHeaders
	r.Body = data[hdrEnd+4 : totalSize]
	r.state = stateDone

	return totalSize, nil
}

// RequestFromReader parses the HTTP request from a streaming reader.
func RequestFromReader(reader io.Reader) (*Request, error) {
	req := &Request{state: stateInitialized}
	buf := make([]byte, 0, 1024) //this is our buffers duh
	tmp := make([]byte, 8)

	for req.state != stateDone {
		n, err := reader.Read(tmp)
		if n > 0 {
			buf = append(buf, tmp[:n]...)

			// Try to parse what we have so far
			consumed, parseErr := req.parse(buf)
			if parseErr != nil {
				return nil, parseErr
			}
			if consumed > 0 {
				// Remove consumed bytes from buffer
				buf = buf[consumed:]
			}
		}

		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}

	if req.state != stateDone {
		return nil, errors.New("incomplete request")
	}

	return req, nil
}
