package main

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// chunkReader simulates reading a variable number of bytes per chunk from a network connection.
type chunkReader struct {
	data            string
	numBytesPerRead int
	pos             int
}

func (cr *chunkReader) Read(p []byte) (n int, err error) {
	if cr.pos >= len(cr.data) {
		return 0, io.EOF
	}
	endIndex := cr.pos + cr.numBytesPerRead
	if endIndex > len(cr.data) {
		endIndex = len(cr.data)
	}
	n = copy(p, cr.data[cr.pos:endIndex])
	cr.pos += n
	return n, nil
}

func TestGoodGETRequestLineChunked(t *testing.T) {
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 3,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	assert.Equal(t, "localhost:42069", r.Headers["host"])
	assert.Equal(t, "curl/7.81.0", r.Headers["user-agent"])
	assert.Equal(t, "*/*", r.Headers["accept"])
}

func TestGoodGETRequestLineWithPathChunked(t *testing.T) {
	reader := &chunkReader{
		data:            "GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n",
		numBytesPerRead: 1,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
}

func TestGoodPOSTRequestWithBody(t *testing.T) {
	reader := &chunkReader{
		// Added Content-Length: 11 because "hello=world" is 11 bytes
		data:            "POST /submit HTTP/1.1\r\nHost: localhost:42069\r\nContent-Type: text/plain\r\nContent-Length: 11\r\n\r\nhello=world",
		numBytesPerRead: 4,
	}
	r, err := RequestFromReader(reader)
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "POST", r.RequestLine.Method)
	assert.Equal(t, "/submit", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	assert.Equal(t, "hello=world", string(r.Body))
}

func TestInvalidNumberOfPartsInRequestLine(t *testing.T) {
	reader := &chunkReader{
		data:            "/coffee HTTP/1.1\r\nHost: localhost:42069\r\n\r\n",
		numBytesPerRead: 10,
	}
	_, err := RequestFromReader(reader)
	require.Error(t, err)
}

func TestInvalidMethodRequestLine(t *testing.T) {
	reader := &chunkReader{
		data:            "get / HTTP/1.1\r\nHost: localhost:42069\r\n\r\n",
		numBytesPerRead: 10,
	}
	_, err := RequestFromReader(reader)
	require.Error(t, err)
}

func TestInvalidVersionRequestLine(t *testing.T) {
	reader := &chunkReader{
		data:            "GET / HTTP/2.0\r\nHost: localhost:42069\r\n\r\n",
		numBytesPerRead: 10,
	}
	_, err := RequestFromReader(reader)
	require.Error(t, err)
}

func TestChunkSizes(t *testing.T) {
	data := "GET / HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"
	for size := 1; size <= len(data); size++ {
		reader := &chunkReader{
			data:            data,
			numBytesPerRead: size,
		}
		r, err := RequestFromReader(reader)
		require.NoError(t, err)
		require.NotNil(t, r)
		assert.Equal(t, "GET", r.RequestLine.Method)
		assert.Equal(t, "/", r.RequestLine.RequestTarget)
		assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
	}
}

func TestIncompleteRequest(t *testing.T) {
	reader := &chunkReader{
		data:            "GET / HTTP/1.1\r\nHost: localhost:42069\r\n", // missing \r\n\r\n
		numBytesPerRead: 5,
	}
	_, err := RequestFromReader(reader)
	require.Error(t, err)
}

func TestEmptyRequest(t *testing.T) {
	reader := &chunkReader{
		data:            "",
		numBytesPerRead: 1,
	}
	_, err := RequestFromReader(reader)
	require.Error(t, err)
}

func TestStandardReader(t *testing.T) {
	r, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:42069\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)
}
