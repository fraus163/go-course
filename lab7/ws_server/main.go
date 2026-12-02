package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Разрешаем подключения с любых источников
	},
}

// Hub управляет активными клиентами и рассылкой сообщений
type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.Mutex
}

func newHub() *Hub {
	return &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}
}

func (h *Hub) run() {
	for {
		select {
		case conn := <-h.register:
			h.mu.Lock()
			h.clients[conn] = true
			h.mu.Unlock()
			log.Printf("[WebSocket] Новый клиент подключен: %s", conn.RemoteAddr())

		case conn := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
				log.Printf("[WebSocket] Клиент отключен: %s", conn.RemoteAddr())
			}
			h.mu.Unlock()

		case message := <-h.broadcast:
			h.mu.Lock()
			for conn := range h.clients {
				err := conn.WriteMessage(websocket.TextMessage, message)
				if err != nil {
					log.Printf("[WebSocket] Ошибка отправки клиенту %s: %v", conn.RemoteAddr(), err)
					conn.Close()
					delete(h.clients, conn)
				}
			}
			h.mu.Unlock()
		}
	}
}

func (h *Hub) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("Ошибка обновления до WebSocket: %v", err)
		return
	}

	h.register <- conn

	defer func() {
		h.unregister <- conn
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("Ошибка чтения: %v", err)
			}
			break
		}

		formattedMsg := fmt.Sprintf("[%s]: %s", conn.RemoteAddr(), string(message))
		log.Printf("[Чат] %s", formattedMsg)

		// Рассылаем всем подключенным клиентам
		h.broadcast <- []byte(formattedMsg)
	}
}

// Простая HTML-страница для проверки работы чата через браузер
func serveHome(w http.ResponseWriter, r *http.Request) {
	html := `<!DOCTYPE html>
<html>
<head><meta charset="utf-8"><title>WebSocket Chat</title></head>
<body>
    <h2>Лабораторная работа 7: WebSocket Чат</h2>
    <div id="chat" style="border: 1px solid #ccc; height: 300px; overflow-y: scroll; padding: 10px; margin-bottom: 10px;"></div>
    <input type="text" id="msgInput" placeholder="Введите сообщение..." style="width: 300px;">
    <button onclick="send()">Отправить</button>
    <script>
        const ws = new WebSocket("ws://" + window.location.host + "/ws");
        const chat = document.getElementById("chat");
        ws.onmessage = (event) => {
            const p = document.createElement("div");
            p.textContent = event.data;
            chat.appendChild(p);
            chat.scrollTop = chat.scrollHeight;
        };
        function send() {
            const input = document.getElementById("msgInput");
            if (input.value) {
                ws.send(input.value);
                input.value = "";
            }
        }
    </script>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(html))
}

func main() {
	hub := newHub()
	go hub.run()

	http.HandleFunc("/", serveHome)
	http.HandleFunc("/ws", hub.handleWS)

	log.Println("WebSocket-сервер запущен на http://localhost:8082")
	if err := http.ListenAndServe(":8082", nil); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}
