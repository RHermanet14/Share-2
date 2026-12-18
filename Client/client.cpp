#include <winsock2.h>
#include <ws2tcpip.h>
#include <iostream>

#ifdef _MSC_VER
#pragma comment(lib, "Ws2_32.lib")
#endif

int main() {
    WSADATA wsaData;
    if (WSAStartup(MAKEWORD(2, 2), &wsaData) != 0) return 1;

    SOCKET connectSocket = socket(AF_INET, SOCK_STREAM, IPPROTO_TCP);
    if (connectSocket == INVALID_SOCKET) {
        WSACleanup();
        return 1;
    }

    // Configure server address (127.0.0.1 for local testing)
    sockaddr_in serverAddr{};
    serverAddr.sin_family = AF_INET;
    serverAddr.sin_port = htons(8080);
    inet_pton(AF_INET, "127.0.0.1", &serverAddr.sin_addr);

    // Connect to the server
    if (connect(connectSocket, (sockaddr*)&serverAddr, sizeof(serverAddr)) == SOCKET_ERROR) {
        std::cerr << "Unable to connect to server: " << WSAGetLastError() << "\n";
        closesocket(connectSocket);
        WSACleanup();
        return 1;
    }

    // Send and receive data
    const char* msg = "Hello from client!";
    send(connectSocket, msg, static_cast<int>(strlen(msg)), 0);

    char buffer[512] = {0};
    int bytesReceived = recv(connectSocket, buffer, sizeof(buffer) - 1, 0);
    if (bytesReceived > 0) {
        std::cout << "Server replied: " << buffer << "\n";
    }

    closesocket(connectSocket);
    WSACleanup();
    return 0;
}
