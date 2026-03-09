package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {

	fmt.Println("Logs from your program will appear here!")
	// tcp is Transmission Control Protocol and is best for now because i want and need every byte to arrive
	// 0000 stand for listen to any entry of my computer ip,wifi,wired connection etc
	// l = a connection of a computer
	// 4221 just a port number
	// creates a queue (back log ) of clients who tries to connect (until .accept)
	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}
	// we need infinte loop so we can get multiple requests
	for {
		// set up a var of connection type (holds the ip and the port and the pipe itself )
		var connection net.Conn
		// accepts get the connection of a client
		// return 1. client 2. error
		connection, err = l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}
		// before we goes through the request we must create a reader
		reader := bufio.NewReader(connection)
		// go from the start and stop when you see the end of the line which means we arrived to the end of the Method
		//(the next line request target/path , and the third line is Http version )
		line, err := reader.ReadString('\n')
		// now that we have the first line (request line) we need to split the message to what we need to check
		var parts []string
		// we will receive a slice of strings
		parts = strings.Split(line, " ")
		path := parts[1]
		// creates slice with the message for the client
		// \r\n without these the client wont know if we finished sending the headers and the status
		var message []byte
		// will use it to send the appropiate message according to the message body ----------------------------
		switch path {
		case "/":
			message = []byte("HTTP/1.1 200 OK\r\n\r\n")
		default:
			message = []byte("HTTP/1.1 404 Not Found\r\n\r\n")
		}
		// send the message according to what request we got
		_, err = connection.Write(message)

		if err != nil {
			fmt.Println("Error writing to connection: ", err.Error())
			os.Exit(1)
		}

		// without close the client won't know if we finished sending the message
		connection.Close()
	}

}
