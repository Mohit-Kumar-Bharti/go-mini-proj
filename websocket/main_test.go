package main

import (
	"fmt"
	"log"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type TestConfig struct {
	ClientCount int
}

func DialServer(wg *sync.WaitGroup) {

	defer wg.Done()
	dialer := websocket.DefaultDialer

	conn, _, err := dialer.Dial(fmt.Sprintf("ws://localhost%s", WSPort), nil)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(conn.LocalAddr().String())
	time.Sleep(1 * time.Second)
	conn.Close()
}
func TestConnection(t *testing.T) {

	go createServer()
	// waiting for server to be up, we don't need to run main separately for running tcs
	time.Sleep(1 * time.Second)

	testConfig := TestConfig{
		ClientCount: 50,
	}

	wg := new(sync.WaitGroup)

	for range testConfig.ClientCount {
		wg.Add(1)

		go DialServer(wg)
	}

	wg.Wait()
}
