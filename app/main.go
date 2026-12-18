package main

import (
	"fmt"
	"net"
	"os"
	"sync"
	"time"
)

func handleConn(wg *sync.WaitGroup, conn net.Conn) {
	defer wg.Done()

	buff := make([]byte, 1000000)
	var t time.Time
	conn.SetReadDeadline(t)
	for {

		n, err := conn.Read(buff)
		if err != nil {
			os.Exit(1)
		}

		fmt.Println("received", string(buff), n)

		conn.Write([]byte("+PONG\r\n"))
		fmt.Println("responded with PONG. Exiting")
	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage
	//
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	fmt.Println("Listening to new connections at port 6379")

	for {

		conn, err := l.Accept()
		fmt.Println("Connection accepted", conn)
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		var wg sync.WaitGroup
		wg.Add(1)
		go handleConn(&wg, conn)
	}
}
