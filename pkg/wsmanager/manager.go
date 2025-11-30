package wsmanager

import (
	"context"
	"sync"

	"github.com/gofiber/websocket/v2"
)

type ManagerI interface {
	AddConnection(ctx context.Context, userID string, conn *websocket.Conn)
	RemoveConnection(ctx context.Context, userID string)
	GetConnection(ctx context.Context, userID string) (*websocket.Conn, bool)
	BroadcastToUser(ctx context.Context, userID string, message []byte) error
	BroadcastToAll(ctx context.Context, message []byte)
}

type defaultManager struct {
	connections map[string]*websocket.Conn
	mutex       sync.RWMutex
}

var instance ManagerI
var once sync.Once

func GetDefaultManager() ManagerI {
	once.Do(func() {
		instance = &defaultManager{
			connections: make(map[string]*websocket.Conn),
		}
	})
	return instance
}

func (m *defaultManager) AddConnection(ctx context.Context, userID string, conn *websocket.Conn) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.connections[userID] = conn
}

func (m *defaultManager) RemoveConnection(ctx context.Context, userID string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	delete(m.connections, userID)
}

func (m *defaultManager) GetConnection(ctx context.Context, userID string) (*websocket.Conn, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	conn, exists := m.connections[userID]
	return conn, exists
}

func (m *defaultManager) BroadcastToUser(ctx context.Context, userID string, message []byte) error {
	m.mutex.RLock()
	conn, exists := m.connections[userID]
	m.mutex.RUnlock()

	if !exists {
		return nil
	}

	return conn.WriteMessage(websocket.TextMessage, message)
}

func (m *defaultManager) BroadcastToAll(ctx context.Context, message []byte) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, conn := range m.connections {
		conn.WriteMessage(websocket.TextMessage, message)
	}
}
