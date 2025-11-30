package driver

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// SessionInfo 表示会话信息
type SessionInfo struct {
	SessionID string    `json:"session_id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
	LastUsed  time.Time `json:"last_used"`
	ExpiresAt time.Time `json:"expires_at"`
}

// SessionManager 管理用户会话
type SessionManager struct {
	storagePath string
	sessions    map[string]*SessionInfo
	mutex       sync.RWMutex
	timeout     time.Duration
}

// NewSessionManager 创建一个新的会话管理器
func NewSessionManager(storagePath string, timeout time.Duration) (*SessionManager, error) {
	// 确保存储目录存在
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create session storage directory: %w", err)
	}

	manager := &SessionManager{
		storagePath: storagePath,
		sessions:    make(map[string]*SessionInfo),
		timeout:     timeout,
	}

	// 尝试加载已保存的会话
	if err := manager.loadSessions(); err != nil {
		// 记录错误但不阻止初始化
		fmt.Printf("Warning: failed to load sessions: %v\n", err)
	}

	return manager, nil
}

// CreateSession 创建一个新的会话
func (sm *SessionManager) CreateSession(userID, username string) (*SessionInfo, error) {
	// 生成随机会话ID
	sessionID, err := generateSessionID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate session ID: %w", err)
	}

	now := time.Now()
	session := &SessionInfo{
		SessionID: sessionID,
		UserID:    userID,
		Username:  username,
		CreatedAt: now,
		LastUsed:  now,
		ExpiresAt: now.Add(sm.timeout),
	}

	// 保存会话
	sm.mutex.Lock()
	sm.sessions[sessionID] = session
	sm.mutex.Unlock()

	// 持久化会话
	if err := sm.saveSession(session); err != nil {
		return nil, fmt.Errorf("failed to save session: %w", err)
	}

	return session, nil
}

// GetSession 获取会话信息
func (sm *SessionManager) GetSession(sessionID string) (*SessionInfo, error) {
	sm.mutex.RLock()
	session, exists := sm.sessions[sessionID]
	sm.mutex.RUnlock()

	if !exists {
		// 尝试从文件加载
		session, err := sm.loadSessionFromFile(sessionID)
		if err != nil {
			return nil, fmt.Errorf("session not found: %s", sessionID)
		}

		// 检查会话是否过期
		if time.Now().After(session.ExpiresAt) {
			// 删除过期会话文件
			os.Remove(sm.getSessionFilePath(sessionID))
			return nil, fmt.Errorf("session expired: %s", sessionID)
		}

		// 更新最后使用时间
		session.LastUsed = time.Now()

		// 更新内存缓存
		sm.mutex.Lock()
		sm.sessions[sessionID] = session
		sm.mutex.Unlock()

		return session, nil
	}

	// 检查会话是否过期
	if time.Now().After(session.ExpiresAt) {
		// 删除过期会话
		sm.DeleteSession(sessionID)
		return nil, fmt.Errorf("session expired: %s", sessionID)
	}

	return session, nil
}

// UpdateSession 更新会话信息
func (sm *SessionManager) UpdateSession(session *SessionInfo) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// 检查会话是否存在
	if _, exists := sm.sessions[session.SessionID]; !exists {
		return fmt.Errorf("session not found: %s", session.SessionID)
	}

	// 更新最后使用时间
	session.LastUsed = time.Now()
	sm.sessions[session.SessionID] = session

	// 持久化更新
	return sm.saveSession(session)
}

// DeleteSession 删除会话
func (sm *SessionManager) DeleteSession(sessionID string) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// 从内存中删除
	if _, exists := sm.sessions[sessionID]; exists {
		delete(sm.sessions, sessionID)
	}

	// 从文件系统中删除
	return os.Remove(sm.getSessionFilePath(sessionID))
}

// RefreshSession 刷新会话过期时间
func (sm *SessionManager) RefreshSession(sessionID string) error {
	session, err := sm.GetSession(sessionID)
	if err != nil {
		return err
	}

	// 更新过期时间
	session.ExpiresAt = time.Now().Add(sm.timeout)
	session.LastUsed = time.Now()

	return sm.UpdateSession(session)
}

// IsValid 检查会话是否有效
func (sm *SessionManager) IsValid(sessionID string) bool {
	_, err := sm.GetSession(sessionID)
	return err == nil
}

// ListSessions 列出所有会话
func (sm *SessionManager) ListSessions() []*SessionInfo {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	sessions := make([]*SessionInfo, 0, len(sm.sessions))
	for _, session := range sm.sessions {
		// 过滤过期会话
		if time.Now().Before(session.ExpiresAt) {
			sessions = append(sessions, session)
		}
	}

	return sessions
}

// CleanupExpiredSessions 清理过期会话
func (sm *SessionManager) CleanupExpiredSessions() int {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	now := time.Now()
	expiredCount := 0

	for sessionID, session := range sm.sessions {
		if now.After(session.ExpiresAt) {
			delete(sm.sessions, sessionID)
			os.Remove(sm.getSessionFilePath(sessionID))
			expiredCount++
		}
	}

	return expiredCount
}

// 生成随机会话ID
func generateSessionID() (string, error) {
	bytes := make([]byte, 16)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

// 获取会话文件路径
func (sm *SessionManager) getSessionFilePath(sessionID string) string {
	return filepath.Join(sm.storagePath, sessionID+".json")
}

// 保存会话到文件
func (sm *SessionManager) saveSession(session *SessionInfo) error {
	filePath := sm.getSessionFilePath(session.SessionID)
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	return encoder.Encode(session)
}

// 从文件加载会话
func (sm *SessionManager) loadSessionFromFile(sessionID string) (*SessionInfo, error) {
	filePath := sm.getSessionFilePath(sessionID)
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var session SessionInfo
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&session); err != nil {
		return nil, err
	}

	return &session, nil
}

// 加载所有会话
func (sm *SessionManager) loadSessions() error {
	files, err := os.ReadDir(sm.storagePath)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, file := range files {
		if file.IsDir() || filepath.Ext(file.Name()) != ".json" {
			continue
		}

		// 获取会话ID
		sessionID := file.Name()[:len(file.Name())-5]
		session, err := sm.loadSessionFromFile(sessionID)
		if err != nil {
			fmt.Printf("Warning: failed to load session %s: %v\n", sessionID, err)
			continue
		}

		// 只加载未过期的会话
		if now.Before(session.ExpiresAt) {
			sm.sessions[sessionID] = session
		} else {
			// 删除过期会话文件
			os.Remove(sm.getSessionFilePath(sessionID))
		}
	}

	return nil
}
