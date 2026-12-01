
import socket

with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server:
    server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)

    server.bind(("127.0.0.1", 8080))
    server.listen()

    print("Server listening on 8080")

    conn, addr = server.accept()

    with conn:
        print("Client connected:", addr)

        request = conn.recv(1024)
        print("Browser request:")
        print(request.decode(errors="replace"))

        response = (
            "HTTP/1.1 200 OK\r\n"
            "Content-Type: text/html\r\n"
            "Content-Length: 43\r\n"
            "Connection: close\r\n"
            "\r\n"
            "<html><body><h1>Hello!</h1></body></html>"
        )

        conn.sendall(response.encode())
