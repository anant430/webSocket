package main

import (
	// "bufio"
	"fmt"
	// "net"
	"net/http"
	"chat_system/cmd/client"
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
	for {
		response:=tcpclient.SendMessage(msg)
		if response != "" {
			fmt.Fprintf(w, "Server response: %s", response)
			break
		} else {
			fmt.Println("Waiting for server response...")
		}
	}
}
