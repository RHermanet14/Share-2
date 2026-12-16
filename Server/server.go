package main

import (
	"bufio"
	"fmt"
	"net"
)

func handleTCPConnection(port int) {
	// Listen on local port 8080
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		fmt.Println("Failed to listen on port:", err)
		return
	}
	defer listener.Close()
	fmt.Println("Server is listening on port 8080...")

	for {
		// Accept client connection
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept connection:", err)
			continue
		}
		// Handle the connection (can handle multiple concurrently)
		reader := bufio.NewReader(conn)
		for {
			// Read data sent by client
			message, err := reader.ReadString('\n')
			if err != nil {
				fmt.Println("Error reading data:", err)
				break
			}
			fmt.Printf("Received message: %s", message)
			// Echo the message back to the client
			conn.Write([]byte("Echo: " + message))
		}
	}

}

func handleUDPConnection(port int) {
	// Listen on local port 8081 using UDP
	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", port))
	if err != nil {
		fmt.Println("Failed to resolve address:", err)
		return
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("Failed to listen on UDP:", err)
		return
	}
	defer conn.Close()
	fmt.Println("UDP server is listening on port 8081...")

	buffer := make([]byte, 1024)
	for {
		// Read data sent by client
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("Error reading data:", err)
			continue
		}
		message := string(buffer[:n])
		fmt.Printf("Received message from %s: %s", clientAddr, message)

		// Echo the message back to the client
		_, err = conn.WriteToUDP([]byte("Echo: "+message), clientAddr)
		if err != nil {
			fmt.Println("Failed to send message:", err)
		}
	}
}

func main() {
	go handleTCPConnection(8080)
	go handleUDPConnection(8081)
}
