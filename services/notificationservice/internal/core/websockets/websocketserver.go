package websockets

import (
	"fmt"
	"net/http"
	"net/url"
	"notificationservice/internal/core/websockets/http-server/server"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

// Client infor
type WSClientInfo struct {
	Addr string
	conn *websocket.Conn
	URL  *url.URL
}

func NewWSClientInfo(addr string, con *websocket.Conn, url *url.URL) *WSClientInfo {
	return &WSClientInfo{
		Addr: addr,
		conn: con,
		URL:  url,
	}
}

func (ws *WSClientInfo) Send(messageType int, data []byte) error {
	return ws.conn.WriteMessage(messageType, data)
}

func (ws *WSClientInfo) Recv() (messageType int, p []byte, err error) {
	return ws.conn.ReadMessage()
}

func (ws *WSClientInfo) Close() error {
	return ws.conn.Close()
}

func (ws *WSClientInfo) IsConnected() bool {
	deadline := time.Now().Add(time.Second)
	err := ws.conn.WriteControl(websocket.PingMessage, []byte{}, deadline)
	return err == nil || !strings.Contains(err.Error(), "use of closed network connection")
}

// MessageHandler defines a custom callback for incoming messages
type MessageHandler func(wsclient *WSClientInfo)

// WebSocketServer manages multiple websocket clients
type WebSocketServer struct {
	httpserver *server.HttpServer
	upgrader   websocket.Upgrader

	connections sync.Map // map[string]*websocket.Conn
	handler     MessageHandler
}

// Constructor
func NewWebSocketServer(address string) *WebSocketServer {
	s := &WebSocketServer{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true }, // allow any origin
		},
	}

	router := mux.NewRouter()
	router.HandleFunc("/ws", s.handleUpgrade)
	s.httpserver = server.NewHttpServer(address, router)
	return s
}

// Start HTTP + WS server
func (s *WebSocketServer) Open() error {
	fmt.Println("Starting WebSocket server...")
	if err := s.httpserver.Start(); err != nil {
		return err
	}
	return nil
}

func (s *WebSocketServer) handleUpgrade(w http.ResponseWriter, r *http.Request) {
	println("asdsdjsdjsd")
	ws, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("[WebSocketServer] Upgrade error:", err)
		return
	}

	u := &url.URL{
		Scheme:   "ws",
		Host:     r.Host,
		Path:     r.URL.Path,
		RawQuery: r.URL.Query().Encode(),
	}

	fmt.Println(u)
	// Send "Hello world" immediately to the client
	// err = ws.WriteMessage(websocket.TextMessage, []byte("Hello world"))
	// if err != nil {
	// 	fmt.Println("[WebSocketServer] WriteMessage error:", err)
	// 	ws.Close()
	// 	return
	// }

	addr := ws.RemoteAddr().String()
	wsc := NewWSClientInfo(addr, ws, u)
	fmt.Printf("New client connected: %s \n", addr)

	s.connections.Store(addr, wsc)
	go s.newConnection(wsc)
}

// Listen for messages from a specific client
func (s *WebSocketServer) newConnection(wsclient *WSClientInfo) {
	if s.handler != nil {
		s.handler(wsclient)
	}
}

// Stop HTTP server and close all clients
func (s *WebSocketServer) Close() error {
	fmt.Println("Stopping WebSocket server...")

	s.connections.Range(func(key, value any) bool {
		conn := value.(*WSClientInfo)
		conn.Close()
		return true
	})

	if err := s.httpserver.Stop(); err != nil {
		return err
	}
	return nil
}

func (s *WebSocketServer) GetWSClientInfo(addr string) (*WSClientInfo, bool) {
	value, ok := s.connections.Load(addr)
	if !ok {
		return nil, false
	}
	wsc, ok := value.(*WSClientInfo)
	return wsc, ok
}

// RegisterHandler allows external modules to handle incoming messages
func (s *WebSocketServer) OnNewConnection(handler MessageHandler) {
	s.handler = handler
}
