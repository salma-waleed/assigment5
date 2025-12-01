// client.go
package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:1234")
	if err != nil {
		fmt.Println("Could not connect:", err)
		return
	}
	defer conn.Close()

	// Receive loop (goroutine)
	go func() {
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			fmt.Println(scanner.Text())
		}
	}()

	// Send name first
	fmt.Print("Enter your username: ")
	reader := bufio.NewReader(os.Stdin)
	name, _ := reader.ReadString('\n')
	fmt.Fprint(conn, name)

	// Send messages
	fmt.Println("Connected! Start typing (type /quit to exit)")
	for {
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "/quit" || text == "exit" {
			return
		}
		if text != "" {
			fmt.Fprintf(conn, "%s\n", text)
		}
	}
}
