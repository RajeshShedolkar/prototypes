import socket

with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as server:
    server.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    server.bind(("127.0.0.1", 8000))
    server.listen()

    print("Server listening on 8080")

    conn, addr = server.accept()
    with conn:
        print("Client connected:", addr)
        print("Connection socket:", conn)
