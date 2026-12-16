package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func handleTCPConnection(port int) {
	// Connect to the server (localhost:8080)
	conn, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		fmt.Println("Failed to connect to server:", err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		// Read user input from standard input
		fmt.Print("Enter message: ")
		message, _ := reader.ReadString('\n')
		// Send the message to the server
		_, err := conn.Write([]byte(message))
		if err != nil {
			fmt.Println("Failed to send message:", err)
			return
		}
		// Receive echoed message from the server
		response, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("Failed to receive message:", err)
			return
		}
		fmt.Print("Server echo: " + response)
	}
}

func handleUDPConnection(port int) {
	// Resolve server address
	serverAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		fmt.Println("Failed to resolve server address:", err)
		return
	}

	// Create a UDP connection (actually connectionless)
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		fmt.Println("Failed to connect to UDP server:", err)
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(os.Stdin)
	for {
		// Read user input from standard input
		fmt.Print("Enter message: ")
		message, _ := reader.ReadString('\n')
		// Send message to the server
		_, err := conn.Write([]byte(message))
		if err != nil {
			fmt.Println("Failed to send message:", err)
			return
		}
		// Receive echoed message from the server
		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Failed to receive message:", err)
			return
		}
		fmt.Print("Server echo: " + string(buffer[:n]))
	}
}

func main() {
	go handleTCPConnection(8080)
	go handleUDPConnection(8081)
}
