package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
)

func checkError(e error) {
	if e != nil {
		fmt.Print(e)
	}
}

// func getLinesChannel(file io.ReadCloser) <-chan string {
// 	currentLine := make([]byte, 0)
// 	channel := make(chan string)
// 	go func() {
// 		for {
// 			text := make([]byte, 8)
// 			n, err := file.Read(text)
// 			if err != nil {
// 				if err == io.EOF {
// 					channel <- string(currentLine)
// 					close(channel)
// 					break
// 				}
// 			}
// 			var slice1 []byte
// 			var slice2 []byte
// 			flag := false
// 			for i := 0; i < n; i++ {
// 				if !flag && text[i] == '\n' {
// 					flag = true
// 					currentLine = append(currentLine, slice1...)
// 					channel <- string(currentLine)
// 					currentLine = make([]byte, 0)
// 					continue
// 				}
// 				if flag {
// 					slice2 = append(slice2, text[i])
// 				} else if !flag {
// 					slice1 = append(slice1, text[i])
// 				}
// 			}
// 			if flag {
// 				currentLine = append(currentLine, slice2...)
// 				continue
// 			}
// 			currentLine = append(currentLine, slice1...)
// 		}
// 	}()
// 	return channel
// }

func main() {
	port := ":42069"
	ln, err := net.Listen("tcp", port)
	fmt.Println("Listening port " + port)
	if err != nil {
		fmt.Println("Error while listening at " + port)
	}
	for {
		conn, err := ln.Accept()
		checkError(err)
		fmt.Println("Connection has been accepted")
		requiredRequest, err := request.RequestFromReader(conn)
		checkError(err)
		reqLine := requiredRequest.RequestLine
		fmt.Printf("Request Line: \n- Method: %s\n- Target: %s\n- Version: %s",
			reqLine.Method, reqLine.RequestTarget, reqLine.HttpVersion,
		)
		fmt.Println()
		fmt.Println("Client closed the connection")
	}
}
