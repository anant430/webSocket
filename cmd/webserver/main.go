package main

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
)

func main() {
	http.HandleFunc("/send", helloHandler)
	fmt.Println("Starting server on port 8080")
	http.ListenAndServe(":8080", nil)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	msg := r.URL.Query().Get("msg")
	if msg == "" {
		http.Error(w, "No message provided", http.StatusBadRequest)
		return
	}

	conn, err := net.Dial("tcp", "localhost:8081")
	if err != nil {
		http.Error(w, "Failed to connect to server", http.StatusInternalServerError)
		return
	}
	defer conn.Close()

	// Send the message to TCP server
	_, err = fmt.Fprintf(conn, "%s\n", msg)
	if err != nil {
		http.Error(w, "Failed to send message to server", http.StatusInternalServerError)
		return
	}

	// Read the response from TCP server using buffered reader
	reader := bufio.NewReader(conn)
	response, err := reader.ReadString('\n')
	if err != nil {
		http.Error(w, "Failed to read server response", http.StatusInternalServerError)
		return
	}

	// Send the response back to the client
	w.Write([]byte(response))
}
