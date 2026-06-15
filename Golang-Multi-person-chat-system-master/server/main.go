package main

import (
	"fmt"
	"net"
	"os"
)

func init() {
	// Use REDIS_ADDR env if provided, otherwise default to localhost:6379
	address := os.Getenv("REDIS_ADDR")
	if address == "" {
		address = "localhost:6379"
	}
	initPool(address)
	initUserDao()
	initMessageDao()
}

func main() {

	fmt.Println("Server is listening on port 9876...")
	listen, err := net.Listen("tcp", "0.0.0.0:9876")
	if err != nil {
		fmt.Println("net listen err =", err)
		return
	}

	// After listening, wait for client connections
	for {
		fmt.Println("Waiting for client connections")
		conn, err := listen.Accept()
		if err != nil {
			fmt.Println("listen accept err =", err)
		}

		// When connected, start a goroutine to maintain communication with the client
		go process(conn)

	}

}
