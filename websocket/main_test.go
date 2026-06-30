package main

import (
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type TestConfig struct {
	ClientCount int
	wg          *sync.WaitGroup
	brMsgCnt    atomic.Int64
	target      int
}

func DialServer(tc *TestConfig) *websocket.Conn {

	exitCh := make(chan struct{})

	dialer := websocket.DefaultDialer

	conn, _, err := dialer.Dial(fmt.Sprintf("ws://localhost%s", WSPort), nil)

	go func() {
		<-exitCh
		tc.wg.Done()
		conn.Close()

	}()

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(conn.LocalAddr().String())
	// time.Sleep(1 * time.Second)

	go func() {
		for {
			time.Sleep(1 * time.Second)
			if tc.target == int(tc.brMsgCnt.Load()) {
				close(exitCh)
				return
			}

		}
	}()
	go func() {

		for {
			//bcz this ReadMessage() will block until conn is closed or any error happens
			//we know that broadcase is over but conn will keep waiting
			//but when target is reached , it will call exitCH
			//And finally, conn.close() will be called
			_, b, err := conn.ReadMessage()
			if err != nil {
				return
			}

			if len(b) > 0 {
				tc.brMsgCnt.Add(1)
			}

		}
	}()
	return conn
}
func TestConnection(t *testing.T) {

	go createServer()
	// waiting for server to be up, we don't need to run main separately for running tcs
	time.Sleep(1 * time.Second)

	brCount := 3
	clientCount := 2

	testConfig := TestConfig{
		ClientCount: clientCount,
		wg:          new(sync.WaitGroup),
		brMsgCnt:    atomic.Int64{},
		target:      brCount * (clientCount + 1),
	}

	for range testConfig.ClientCount {
		testConfig.wg.Add(1)

		go DialServer(&testConfig)
	}

	testConfig.wg.Add(1)

	brClientConn := DialServer(&testConfig)

	for range brCount {
		msg := &ReqMsg{
			MsgType: MsgType_Broadcast,
			Data:    "Hello from test",
			Client:  NewClient(brClientConn),
		}
		fmt.Printf("braod client id is %s\n", msg.Client.ID)
		time.Sleep(100 * time.Millisecond)
		err := brClientConn.WriteJSON(msg)
		if err != nil {
			fmt.Println("error producing json msg in test ")
			return
		}

	}

	testConfig.wg.Wait()

	time.Sleep(1 * time.Second)

}
