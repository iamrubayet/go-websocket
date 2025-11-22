package main

import (
	"log"
	"net/http"

	customwebsocket "github.com/iamrubayet/chatserver/websocket"
)

func serverWs(pool *customwebsocket.Pool, w http.ResponseWriter, r *http.Request) {
	conn, err := customwebsocket.Upgrade(w, r)
	if err != nil {
		log.Println(err)
		return
	}
	client := &customwebsocket.Client{Conn: conn, Pool: pool}
	pool.Register <- client
	go client.Read()

}

func setupRoutes() {
	pool := customwebsocket.NewPool()
	go pool.Start()

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serverWs(pool, w, r)

	})
}

func main() {

	setupRoutes()
	log.Println("Chat server started on :9000")
	http.ListenAndServe(":9000", nil)
}
