package tcpclient

import (
	"bufio"
	"fmt"
	"net"
	// "os"
	"strings"
)

func SendMessage(msg string) string {

	conn, err := net.Dial("tcp", "localhost:8081")
	if err != nil {
		panic(err)
	}

	// reader := bufio.NewReader(os.Stdin)
	// fmt.Println("client:")
	// message, _ := reader.ReadString('\n')
	msg = strings.TrimSpace(msg)

	conn.Write([]byte(msg + "\n"))

	serverReader := bufio.NewReader(conn)
	response, err := serverReader.ReadString('\n')
	if err != nil {
		// fmt.Println("Error reading message:", err)
		conn.Close()
		return fmt.Sprint("Error reading message:", err)
	}
	response = strings.TrimSpace(response)
	return response

}
