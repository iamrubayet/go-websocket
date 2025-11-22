package customwebsocket

import "fmt"

type Pool struct {
	Register   chan *Client
	Unregister chan *Client
	Clients    map[*Client]bool
	Broadcast  chan Message
}

func NewPool() *Pool {
	return &Pool{
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan Message),
	}
}

func (pool *Pool) Start() {
	for {
		select {
		case client := <-pool.Register:
			pool.Clients[client] = true
			fmt.Println("Size of Connection Pool: ", len(pool.Clients))
			for k, _ := range pool.Clients {
				fmt.Println("Client in Pool: ", k)
				client.Conn.WriteJSON(Message{Type: 1, Body: "Welcome to WebSocket Server!"})
			}

		case client := <-pool.Unregister:

			delete(pool.Clients, client)
			fmt.Println("Size of Connection Pool: ", len(pool.Clients))
			for k, _ := range pool.Clients {
				fmt.Println("Client in Pool: ", k)
				client.Conn.WriteJSON(Message{Type: 1, Body: "User left the server!"})
			}

		case message := <-pool.Broadcast:
			fmt.Println("Sending message to all clients in Pool")
			for k, _ := range pool.Clients {
				if err := k.Conn.WriteJSON(message); err != nil {
					fmt.Println("Error broadcasting message to client: ", err)
					continue
				}
			}

		}
	}
}
