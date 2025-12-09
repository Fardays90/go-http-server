package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func checkError(err error) {
	if err != nil {
		fmt.Println(err)
	}
}

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	checkError(err)
	conn, err := net.DialUDP("udp", nil, addr)
	checkError(err)
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Start..")
	for {
		fmt.Print("> ")
		text, err := reader.ReadString('\n')
		checkError(err)
		conn.Write([]byte(text))
		fmt.Println()
	}
}
