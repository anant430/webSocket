package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	// fmt.Println("Connection accepted")

	message, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error reading message:", err)
		return
	}
	message = strings.TrimSpace(message)
	fmt.Println("client:", message)

	// Send immediate response

	reader1 := bufio.NewReader(os.Stdin)
	fmt.Println("server:")
	message1, _ := reader1.ReadString('\n')
	message1 = strings.TrimSpace(message1)
	writer.WriteString(message1 + "\n")
	writer.Flush()
}

func main() {
	ln, err := net.Listen("tcp", ":8081")
	if err != nil {
		panic(err)
	}
	defer ln.Close()
	fmt.Println("Server is running on port 8081")

	for {
		conn, err := ln.Accept()
		if err != nil {
			panic(err)
		}
		go handleConnection(conn)
	}
}
