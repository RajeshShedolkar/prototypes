
package main

import (
	"fmt"
	"log"
	"net"
	"net/rpc"
	"os"
)

// RPC function arguments
type Args struct {
	A int
	B int
}

// RPC Server
type Calculator struct{}

// Remote procedure
func (c *Calculator) Add(args Args, reply *int) error {
	*reply = args.A + args.B
	fmt.Println("Received request:", args.A, "+", args.B)
	return nil
}

// Start RPC Server
func startServer() {
	rpc.Register(new(Calculator))

	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("RPC Server listening on port 8080")
	rpc.Accept(listener)
}

// Start RPC Client
func startClient() {
	client, err := rpc.Dial("tcp", "server:8080")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	args := Args{A: 10, B: 20}

	var result int

	err = client.Call("Calculator.Add", args, &result)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("RPC Response:", result)
}

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Use: server or client")
	}

	switch os.Args[1] {
	case "server":
		startServer()
	case "client":
		startClient()
	default:
		log.Fatal("Invalid command")
	}
}
