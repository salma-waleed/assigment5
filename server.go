// server.go
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"time"
)

type Client struct {
	conn   net.Conn
	name   string
	joined time.Time
}

type Server struct {
	clients []*Client
	mu      sync.Mutex
}

func NewServer() *Server {
	return &Server{
		clients: make([]*Client, 0),
	}
}

func (s *Server) broadcast(message string, sender *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, client := range s.clients {
		if client == sender {
			continue // no self-echo
		}
		fmt.Fprintf(client.conn, "%s\n", message)
	}
}

func (s *Server) addClient(c *Client) {
	s.mu.Lock()
	s.clients = append(s.clients, c)
	s.mu.Unlock()

	joinMsg := fmt.Sprintf("*** User %s joined the chat ***", c.name)
	fmt.Println(joinMsg)
	s.broadcast(joinMsg, c)
}

func (s *Server) removeClient(c *Client) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, client := range s.clients {
		if client == c {
			// حذف العنصر من الـ slice بشكل صحيح
			s.clients = append(s.clients[:i], s.clients[i+1:]...)
			break
		}
	}

	leaveMsg := fmt.Sprintf("*** User %s left the chat ***", c.name)
	fmt.Println(leaveMsg)
	s.broadcast(leaveMsg, c)
}

func (s *Server) handleClient(conn net.Conn) {
	defer conn.Close()

	// Ask for username
	fmt.Fprint(conn, "Enter your username: ")
	scanner := bufio.NewScanner(conn)
	if !scanner.Scan() {
		return
	}
	name := strings.TrimSpace(scanner.Text())
	if name == "" {
		name = "anonymous"
	}

	client := &Client{
		conn:   conn,
		name:   name,
		joined: time.Now(),
	}

	s.addClient(client)
	defer s.removeClient(client)

	// Welcome message (only to this client)
	fmt.Fprintf(conn, "Welcome %s! Type your messages below. Type /quit to exit.\n", name)

	// Listen for incoming messages
	for scanner.Scan() {
		text := scanner.Text()
		if text == "/quit" || text == "exit" {
			return
		}
		if strings.TrimSpace(text) == "" {
			continue
		}

		msg := fmt.Sprintf("[%s] %s: %s",
			time.Now().Format("15:04:05"), client.name, text)

		fmt.Println(msg)
		s.broadcast(msg, client)
	}

	if err := scanner.Err(); err != nil && err != io.EOF {
		fmt.Println("Error reading from client:", err)
	}
}

func main() {
	server := NewServer()
	ln, err := net.Listen("tcp", ":1234")
	if err != nil {
		panic(err)
	}
	defer ln.Close()

	fmt.Println("Real-time Chat Server running on :1234")

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Accept error:", err)
			continue
		}
		go server.handleClient(conn)
	}
}
