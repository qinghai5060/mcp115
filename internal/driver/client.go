package driver

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/SheltonZhu/115driver/pkg/driver"
	"github.com/mcp115/internal/config"
)

// Manager 管理115driver客户端实例
type Manager struct {
	config       *config.Config
	clients      map[string]*Client
	mutex        sync.RWMutex
	cleanupTicker *time.Ticker
	stopChan     chan struct{}
}

// Client 包装115driver客户端并添加会话信息
type Client struct {
	Driver    *driver.Pan115Client
	SessionID string
	CreatedAt time.Time
	LastUsed  time.Time
	UserID    string
}

// NewManager 创建一个新的driver管理器
func NewManager(cfg *config.Config) (*Manager, error) {
	mgr := &Manager{
		config:    cfg,
		clients:   make(map[string]*Client),
		stopChan:  make(chan struct{}),
	}

	// 启动清理过期会话的goroutine
	mgr.startCleanupTask()

	return mgr, nil
}

// CreateClient 创建一个新的115driver客户端
func (m *Manager) CreateClient() (*Client, error) {
	// 创建115driver客户端（使用正确的初始化方式）
	panClient := &driver.Pan115Client{}

	// 注意：Pan115Client没有SetTimeout和SetUserAgent方法，已移除这些调用

	client := &Client{
		Driver:    panClient,
		CreatedAt: time.Now(),
		LastUsed:  time.Now(),
	}

	return client, nil
}

// RegisterClient 注册客户端到管理器
func (m *Manager) RegisterClient(sessionID string, client *Client) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查会话数量限制
	if len(m.clients) >= m.config.Session.MaxSessions {
		return fmt.Errorf("max sessions reached: %d", m.config.Session.MaxSessions)
	}

	client.SessionID = sessionID
	m.clients[sessionID] = client

	return nil
}

// GetClient 根据会话ID获取客户端
func (m *Manager) GetClient(sessionID string) (*Client, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	client, exists := m.clients[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}

	// 检查会话是否过期
	if time.Since(client.LastUsed) > m.config.Session.Timeout {
		delete(m.clients, sessionID)
		return nil, fmt.Errorf("session expired: %s", sessionID)
	}

	// 更新最后使用时间
	client.LastUsed = time.Now()

	return client, nil
}

// RemoveClient 移除客户端
func (m *Manager) RemoveClient(sessionID string) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	if _, exists := m.clients[sessionID]; !exists {
		return fmt.Errorf("session not found: %s", sessionID)
	}

	delete(m.clients, sessionID)
	return nil
}

// ListClients 列出所有活跃客户端
func (m *Manager) ListClients() []*Client {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	clients := make([]*Client, 0, len(m.clients))
	for _, client := range m.clients {
		clients = append(clients, client)
	}

	return clients
}

// CountClients 返回活跃客户端数量
func (m *Manager) CountClients() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	return len(m.clients)
}

// startCleanupTask 启动清理过期会话的任务
func (m *Manager) startCleanupTask() {
	// 每5分钟清理一次
	m.cleanupTicker = time.NewTicker(5 * time.Minute)

	go func() {
		for {
			select {
			case <-m.cleanupTicker.C:
				m.cleanupExpiredSessions()
			case <-m.stopChan:
				m.cleanupTicker.Stop()
				return
			}
		}
	}()
}

// cleanupExpiredSessions 清理过期会话
func (m *Manager) cleanupExpiredSessions() {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	now := time.Now()
	expiredCount := 0

	for sessionID, client := range m.clients {
		if now.Sub(client.LastUsed) > m.config.Session.Timeout {
			delete(m.clients, sessionID)
			expiredCount++
		}
	}

	if expiredCount > 0 {
		fmt.Printf("Cleaned up %d expired sessions\n", expiredCount)
	}
}

// Stop 停止管理器和清理任务
func (m *Manager) Stop() {
	close(m.stopChan)

	// 清理所有客户端
	m.mutex.Lock()
	m.clients = make(map[string]*Client)
	m.mutex.Unlock()
}

// WithContext 在上下文中使用客户端（简化版本）
func (c *Client) WithContext(ctx context.Context) *driver.Pan115Client {
	// 直接返回原始driver，因为Pan115Client没有WithContext方法
	return c.Driver
}
