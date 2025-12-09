package request

import (
	"bytes"
	"errors"
	"fmt"
	"io"
)

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type Request struct {
	RequestLine RequestLine
	state       ParserState
}

func checkError(err error) {
	if err != nil {
		fmt.Println(err)
	}
}

type ParserState int

const (
	ParserInitialized ParserState = iota
	ParserDone
)

var stateNames = map[ParserState]string{
	ParserInitialized: "initialized",
	ParserDone:        "done",
}

func (r *Request) isDone() bool {
	return stateNames[r.state] == "done"
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0
	for {
		if stateNames[r.state] == "initialized" {
			rl, readN, err := parseRequestLine(data[read:])
			checkError(err)
			if readN == 0 {
				break
			}
			r.RequestLine = *rl
			read += readN

			r.state = ParserDone
		}
		if stateNames[r.state] == "done" {
			break
		}
	}
	return read, nil
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	newRequest := Request{
		state: ParserInitialized,
	}
	buffer := make([]byte, 1024)
	buffLen := 0
	for !newRequest.isDone() {
		n, err := reader.Read(buffer[buffLen:])
		checkError(err)
		buffLen += n
		readNumber, err := newRequest.parse(buffer[:buffLen])
		copy(buffer, buffer[readNumber:buffLen])
		buffLen -= readNumber
		checkError(err)
	}
	return &newRequest, nil
}

var separator = "\r\n"

func parseRequestLine(b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, []byte(separator))
	if idx == -1 {
		return nil, 0, nil
	}
	startLine := b[:idx]
	read := idx + len(separator)
	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) < 3 {
		return nil, 0, errors.New("incomplete message")
	}
	httpVersionHeader := bytes.Split(parts[2], []byte("/"))
	if len(httpVersionHeader) < 2 || string(httpVersionHeader[1]) != "1.1" || string(httpVersionHeader[0]) != "HTTP" {
		return nil, 0, errors.New("malformed request")
	}
	reqLine := &RequestLine{
		Method:        string(parts[0]),
		HttpVersion:   string(httpVersionHeader[1]),
		RequestTarget: string(parts[1]),
	}
	return reqLine, read, nil
}
