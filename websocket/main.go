package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	WSPort = ":3032"
)

type Client struct {
	ID   string
	mu   *sync.RWMutex
	conn *websocket.Conn
}

func NewClient(conn *websocket.Conn) *Client {
	ID := rand.Text()[:9]
	return &Client{
		ID:   ID,
		mu:   new(sync.RWMutex),
		conn: conn,
	}
}

type Server struct {
	clients     map[string]*Client
	mu          *sync.RWMutex
	joinClient  chan *Client
	leaveClient chan *Client
}

func NewServer() *Server {
	return &Server{
		clients:     make(map[string]*Client),
		mu:          new(sync.RWMutex),
		joinClient:  make(chan *Client),
		leaveClient: make(chan *Client),
	}
}

func (s *Server) AcceptLoop() {
	for {
		select {
		case c := <-s.joinClient:
			s.join(c)
		case c := <-s.leaveClient:
			s.leave(c)

		}
	}
}

func (s *Server) join(c *Client) {
	s.clients[c.ID] = c
	fmt.Printf("client joined with id = %s\n", c.ID)

}

func (s *Server) leave(c *Client) {
	delete(s.clients, c.ID)
	fmt.Printf("client leaved with id = %s\n", c.ID)
}

func (s *Server) HandleWS(w http.ResponseWriter, r *http.Request) {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  512,
		WriteBufferSize: 512,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("error upgrading http conn %v \n", err)
		return
	}

	client := NewClient(conn)

	s.joinClient <- client

}

func createServer() {
	s := NewServer()

	go s.AcceptLoop()

	http.HandleFunc("/", s.HandleWS)

	fmt.Print("listening ws server ")
	log.Fatal(http.ListenAndServe(WSPort, nil))
}

func main() {
	createServer()

}
