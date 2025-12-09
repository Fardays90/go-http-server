package headers

import (
	"bytes"
	"errors"
)

type Headers map[string]string

var crlf = []byte("\r\n")

func NewHeaders() Headers {
	return Headers{}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, crlf)
	if idx == -1 {
		return 0, false, nil
	}
	if idx == 0 {
		return 0, true, nil
	}
	read := idx + len(crlf)
	nwSpace := 0
	if string(data[nwSpace]) == " " {
		for i := 0; i < len(data); i++ {
			if string(data[i]) != " " {
				nwSpace = i
				break
			}
		}
	}
	copy(data, data[nwSpace:])
	idx -= (nwSpace - 1)
	headerParts := bytes.Split(data, []byte(":"))
	if len(headerParts) < 2 {
		return 0, false, errors.New("malformed header")
	}
	if bytes.Contains(headerParts[0], []byte(" ")) {
		return 0, false, errors.New("malformed header space between field name and colon")
	}
	headerKey := string(headerParts[0])
	headerVals := make([][]byte, 0)
	for i := 1; i < len(headerParts); i++ {
		currVal := make([]byte, 0)
		f := false
		for j := 0; j < len(headerParts[i]); j++ {
			if headerParts[i][j] == ' ' || headerParts[i][j] == '\r' || headerParts[i][j] == '\n' {
				continue
			}
			if !f && i != 1 {
				currVal = append(currVal, ':')
				f = true
			}
			currVal = append(currVal, headerParts[i][j])
		}
		headerVals = append(headerVals, currVal)
	}
	headerValueBytes := make([]byte, 0)
	for i := 0; i < len(headerVals); i++ {
		curr := headerVals[i]
		for j := 0; j < len(curr); j++ {
			headerValueBytes = append(headerValueBytes, curr[j])
		}
	}
	headerValue := string(headerValueBytes)
	h[headerKey] = headerValue
	return read, false, nil
}
