package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"sync"

	"github.com/google/uuid"
	socketio "github.com/googollee/go-socket.io"
)

// ChatServer holds room and user mappings
type ChatServer struct {
	mu    sync.Mutex
	Rooms map[string][]string // roomId -> slice of socket IDs
}

func NewChatServer() *ChatServer {
	return &ChatServer{
		Rooms: make(map[string][]string),
	}
}

func (c *ChatServer) CreateRoom(s socketio.Conn) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	roomID := uuid.New().String()
	c.Rooms[roomID] = []string{s.ID()}
	s.Join(roomID)
	fmt.Println("Room created:", roomID)
	return roomID
}

func (c *ChatServer) JoinRoom(s socketio.Conn, roomID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.Rooms[roomID]; ok {
		c.Rooms[roomID] = append(c.Rooms[roomID], s.ID())
		s.Join(roomID)
		fmt.Println(s.ID(), "joined room", roomID)
		return true
	}
	return false
}

func isValidPort(port int) bool {
	return port > 0 && port <= 65535
}
func isPortAvailable(port int) bool {
	if !isValidPort(port) {
		fmt.Println("error: invalid port")
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		fmt.Println("error: port not available")
		return false
	}
	_ = ln.Close()
	return true
}
func main() {
	port := flag.Int("port", 8000, "Port to run the server on (default: 8000)")
	flag.Parse()

	if !isPortAvailable(*port) {
		os.Exit(1)
		return
	}
	server := socketio.NewServer(nil)
	cs := NewChatServer()

	server.OnConnect("/", func(s socketio.Conn) error {
		s.SetContext("")
		fmt.Println("connected:", s.ID())
		return nil
	})

	// Create a new room
	server.OnEvent("/", "create_room", func(s socketio.Conn) {
		roomID := cs.CreateRoom(s)
		s.Emit("room_created", roomID)
	})

	// Join existing room
	server.OnEvent("/", "join_room", func(s socketio.Conn, roomID string) {
		ok := cs.JoinRoom(s, roomID)
		if ok {
			s.Emit("joined", map[string]string{"room": roomID})
		} else {
			s.Emit("error", fmt.Sprintf("Room %s not found", roomID))
		}
	})

	// Handle messages sent in room
	server.OnEvent("/", "message", func(s socketio.Conn, data map[string]string) {
		roomID := data["room"]
		msg := data["msg"]
		fmt.Printf("[%s] %s: %s\n", roomID, s.ID(), msg)
		server.BroadcastToRoom("/", roomID, "message", map[string]string{
			"user": s.ID(),
			"msg":  msg,
		})
	})

	server.OnDisconnect("/", func(s socketio.Conn, reason string) {
		fmt.Println("disconnected:", s.ID(), reason)
	})

	go server.Serve()
	defer server.Close()

	http.Handle("/socket.io/", server)
	http.Handle("/", http.FileServer(http.Dir("./public")))

	portStr := fmt.Sprintf(":%d", *port)
	log.Printf("Serving at localhost%s \n", portStr)
	log.Fatal(http.ListenAndServe(portStr, nil))
}
