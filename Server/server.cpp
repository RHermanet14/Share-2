#include <winsock2.h>
#include <ws2tcpip.h>
#include <iostream>

#ifdef _MSC_VER
#pragma comment(lib, "Ws2_32.lib")
#endif

int main() {
    // 1. Initialize Winsock (Version 2.2)
    WSADATA wsaData;
    if (WSAStartup(MAKEWORD(2, 2), &wsaData) != 0) {
        std::cerr << "WSAStartup failed.\n";
        return 1;
    }

    // 2. Create a TCP socket
    SOCKET listenSocket = socket(AF_INET, SOCK_STREAM, IPPROTO_TCP);
    if (listenSocket == INVALID_SOCKET) {
        std::cerr << "Socket creation failed: " << WSAGetLastError() << "\n";
        WSACleanup();
        return 1;
    }

    // 3. Bind the socket to an IP and port
    sockaddr_in serverAddr{};
    serverAddr.sin_family = AF_INET;
    serverAddr.sin_addr.s_addr = INADDR_ANY; // Listen on all network interfaces
    serverAddr.sin_port = htons(8080);       // Port 8080 in network byte order

    if (bind(listenSocket, (sockaddr*)&serverAddr, sizeof(serverAddr)) == SOCKET_ERROR) {
        std::cerr << "Bind failed: " << WSAGetLastError() << "\n";
        closesocket(listenSocket);
        WSACleanup();
        return 1;
    }

    // 4. Listen for incoming connections
    if (listen(listenSocket, SOMAXCONN) == SOCKET_ERROR) {
        std::cerr << "Listen failed: " << WSAGetLastError() << "\n";
        closesocket(listenSocket);
        WSACleanup();
        return 1;
    }

    std::cout << "Waiting for a client to connect on port 8080...\n";

    // 5. Accept a client connection (blocking)
    SOCKET clientSocket = accept(listenSocket, nullptr, nullptr);
    if (clientSocket != INVALID_SOCKET) {
        char buffer[512] = {0};
        int bytesReceived = recv(clientSocket, buffer, sizeof(buffer) - 1, 0);
        if (bytesReceived > 0) {
            std::cout << "Received: " << buffer << "\n";
            send(clientSocket, "Hello from server!", 18, 0);
        }
        closesocket(clientSocket);
    }

    // 6. Cleanup
    closesocket(listenSocket);
    WSACleanup();
    return 0;
}
