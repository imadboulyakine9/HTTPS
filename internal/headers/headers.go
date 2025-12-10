package headers

import (
	"errors"
	"strings"
)

type Headers map[string]string

// NewHeaders creates a new Headers map
func NewHeaders() Headers {
	return make(Headers)
}

// Parse parses the next header line from data.
// Returns:
//
//	n: number of bytes consumed
//	done: true if we've reached the end of headers (\r\n\r\n)
//	err: any parsing error encountered
func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	str := string(data)

	// Look for CRLF
	idx := strings.Index(str, "\r\n")
	if idx == -1 {
		// Need more data
		return 0, false, nil
	}

	// If CRLF is at the start, we've reached end of headers
	if idx == 0 {
		return 2, true, nil // Consume the \r\n
	}

	line := str[:idx]

	// Find the colon
	colonIdx := strings.Index(line, ":")
	if colonIdx == -1 {
		return 0, false, errors.New("invalid header: missing colon")
	}

	fieldName := line[:colonIdx]
	fieldValue := line[colonIdx+1:]

	// Validate field name characters (RFC 9110 token)
	for _, r := range fieldName {
		if !isTokenChar(r) {
			return 0, false, errors.New("invalid header: invalid character in field name")
		}
	}

	// Field name must not have leading/trailing whitespace before colon
	// Check for spaces immediately before the colon
	if strings.TrimSpace(fieldName) != fieldName {
		return 0, false, errors.New("invalid header: whitespace in field name")
	}

	// Field name must not be empty
	if fieldName == "" {
		return 0, false, errors.New("invalid header: empty field name")
	}

	// Trim whitespace from field value (OWS = optional whitespace)
	fieldValue = strings.TrimSpace(fieldValue)

	// Add to headers map (lowercase key)
	key := strings.ToLower(fieldName)
	if existing, ok := h[key]; ok {
		h[key] = existing + ", " + fieldValue
	} else {
		h[key] = fieldValue
	}

	// Return bytes consumed (line + \r\n)
	return idx + 2, false, nil
}

func isTokenChar(r rune) bool {
	if r >= 'a' && r <= 'z' {
		return true
	}
	if r >= 'A' && r <= 'Z' {
		return true
	}
	if r >= '0' && r <= '9' {
		return true
	}
	switch r {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
		return true
	}
	return false
}
