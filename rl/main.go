package main

import (
	"fmt"
	"log"
	"net/http"
)

var (
	HTTPPort = ":8082"
)

type HttpServer struct {
	rl *RateLimit
}

func NewHttpServer(rl *RateLimit) *HttpServer {
	return &HttpServer{
		rl: rl,
	}
}

func (s *HttpServer) runServer() {
	http.HandleFunc("/rl", s.handleReq)
	fmt.Println("server is running on = ", HTTPPort)
	log.Fatal(http.ListenAndServe(HTTPPort, nil))
}

func (s *HttpServer) handleReq(w http.ResponseWriter, r *http.Request) {
	if !s.rl.Allow() {
		w.WriteHeader(http.StatusTooManyRequests)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func main() {
	maxToken := 10.0
	refillRate := 0.05
	rl := NewRateLimit(maxToken, refillRate)
	server := NewHttpServer(rl)

	server.runServer()

}
