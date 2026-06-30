package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var (
	WSPort = ":3032"
)

type MsgType string

const (
	MsgType_Broadcast MsgType = "broadcast"
)

type ReqMsg struct {
	MsgType MsgType
	Client  *Client
	Data    string
}

type ResMsg struct {
	MsgType  MsgType
	Data     string
	SenderId string
}

func NewResMsg(msg *ReqMsg) *ResMsg {
	return &ResMsg{
		MsgType:  msg.MsgType,
		Data:     msg.Data,
		SenderId: msg.Client.ID,
	}
}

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

func (c *Client) readMsgLoop(srv *Server) {
	defer func() {
		c.conn.Close()
		srv.leaveClient <- c
	}()
	for {
		_, b, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		msg := new(ReqMsg)
		err = json.Unmarshal(b, msg)
		if err != nil {
			fmt.Printf("unalbe to unmarshal the message %v", err)
			continue
		}

		srv.broadcastCH <- msg

	}
}

type Server struct {
	clients     map[string]*Client
	mu          *sync.RWMutex
	joinClient  chan *Client
	leaveClient chan *Client
	broadcastCH chan *ReqMsg
}

func NewServer() *Server {
	return &Server{
		clients:     make(map[string]*Client),
		mu:          new(sync.RWMutex),
		joinClient:  make(chan *Client),
		leaveClient: make(chan *Client),
		broadcastCH: make(chan *ReqMsg),
	}
}

func (s *Server) AcceptLoop() {
	for {
		select {
		case c := <-s.joinClient:
			s.join(c)
		case c := <-s.leaveClient:
			s.leave(c)
		case msg := <-s.broadcastCH:
			cls := make([]*Client, 0)
			for _, cl := range s.clients {
				cls = append(cls, cl)
			}
			go s.broadcast(cls, msg)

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

func (s *Server) broadcast(cls []*Client, msg *ReqMsg) {
	for _, c := range cls {
		if c.ID != msg.Client.ID {
			res := NewResMsg(msg)
			err := c.conn.WriteJSON(res)
			if err != nil {
				fmt.Printf("error sending res to client %v", err)
				continue
			}
		}
	}

	fmt.Println("broadcast sent")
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

	go client.readMsgLoop(s)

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
