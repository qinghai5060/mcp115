package api

import (
	"fmt"

	"github.com/mcp115/internal/config"
)

// 定义所需的接口类型，避免直接导入driver包
type DriverManagerInterface interface {
	GetClient(sessionID string) (interface{}, error)
	CreateClient() (interface{}, error)
	RegisterClient(sessionID string, client interface{}) error
	RemoveClient(sessionID string) error
}

type SessionManagerInterface interface {
	CreateSession(userID, username string) (*SessionInfo, error)
	GetSession(sessionID string) (*SessionInfo, error)
	DeleteSession(sessionID string) error
	IsValid(sessionID string) bool
	RefreshSession(sessionID string) error
	CleanupExpiredSessions() int
}

type SessionInfo struct {
	SessionID string
	UserID    string
	Username  string
}

// Manager 管理所有API处理器
type Manager struct {
	config     *config.Config
	driverMgr  DriverManagerInterface
	sessionMgr SessionManagerInterface
	wrappers   map[string]*DriverWrapper
}

// NewManager 创建一个新的API管理器
func NewManager(cfg *config.Config, driverMgr, sessionMgr interface{}) *Manager {
	// 类型断言
	dm, _ := driverMgr.(DriverManagerInterface)
	sm, _ := sessionMgr.(SessionManagerInterface)
	
	return &Manager{
		config:     cfg,
		driverMgr:  dm,
		sessionMgr: sm,
		wrappers:   make(map[string]*DriverWrapper),
	}
}

// RegisterHandlers 注册所有API处理器
func (m *Manager) RegisterHandlers(server interface{}) {
	// 注册认证相关处理器
	m.registerAuthHandlers(server)
	// 注册上传相关处理器
	m.registerUploadHandlers(server)
	// 注册下载相关处理器
	m.registerDownloadHandlers(server)
	// 注册文件列表和查询相关处理器
	m.registerListHandlers(server)
	// 注册其他操作相关处理器
	m.registerOperationsHandlers(server)
}

// registerUploadHandlers 注册上传相关的处理器
func (m *Manager) registerUploadHandlers(server interface{}) {
	// 尝试使用匿名函数类型进行注册
	if s, ok := server.(interface{
		RegisterHandler(action string, handler func(params interface{}) (interface{}, error))
	}); ok {
		// 注册上传相关处理器
		s.RegisterHandler("UploadFile", m.handleUploadFile)
		s.RegisterHandler("QuickUpload", m.handleQuickUpload)
		s.RegisterHandler("GetUploadStatus", m.handleGetUploadStatus)
		s.RegisterHandler("CreateUploadTask", m.handleCreateUploadTask)
		s.RegisterHandler("UploadByChunk", m.handleUploadByChunk)
	}
}

// GetDriverWrapper 获取或创建与会话关联的驱动包装器
func (m *Manager) GetDriverWrapper(sessionID string) (*DriverWrapper, error) {
	// 检查是否已有包装器
	if wrapper, exists := m.wrappers[sessionID]; exists {
		return wrapper, nil
	}

	// 获取驱动客户端
	driverClient, err := m.driverMgr.GetClient(sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get driver client: %w", err)
	}

	// 创建新的包装器
	wrapper := NewDriverWrapper(driverClient)
	m.wrappers[sessionID] = wrapper

	return wrapper, nil
}

// CreateNewSession 创建新会话并返回驱动包装器
func (m *Manager) CreateNewSession(userID, username string) (string, *DriverWrapper, error) {
	// 创建新的驱动客户端
	driverClient, err := m.driverMgr.CreateClient()
	if err != nil {
		return "", nil, fmt.Errorf("failed to create driver client: %w", err)
	}

	// 创建会话
	sessionInfo, err := m.sessionMgr.CreateSession(userID, username)
	if err != nil {
		return "", nil, fmt.Errorf("failed to create session: %w", err)
	}

	// 注册客户端
	if err := m.driverMgr.RegisterClient(sessionInfo.SessionID, driverClient); err != nil {
		// 清理会话
		m.sessionMgr.DeleteSession(sessionInfo.SessionID)
		return "", nil, fmt.Errorf("failed to register client: %w", err)
	}

	// 创建包装器
	wrapper := NewDriverWrapper(driverClient)
	m.wrappers[sessionInfo.SessionID] = wrapper

	return sessionInfo.SessionID, wrapper, nil
}

// ValidateSession 验证会话是否有效
func (m *Manager) ValidateSession(sessionID string) error {
	// 检查会话是否存在
	if !m.sessionMgr.IsValid(sessionID) {
		return fmt.Errorf("invalid session: %s", sessionID)
	}

	// 检查驱动客户端是否存在
	_, err := m.driverMgr.GetClient(sessionID)
	if err != nil {
		// 如果客户端不存在，清理会话
		m.sessionMgr.DeleteSession(sessionID)
		return fmt.Errorf("session client not found: %w", err)
	}

	// 刷新会话
	if err := m.sessionMgr.RefreshSession(sessionID); err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	return nil
}

// GetSessionInfo 获取会话信息
func (m *Manager) GetSessionInfo(sessionID string) (*SessionInfo, error) {
	if m.sessionMgr == nil {
		return nil, fmt.Errorf("session manager not available")
	}
	return m.sessionMgr.GetSession(sessionID)
}

// DeleteSession 删除会话
func (m *Manager) DeleteSession(sessionID string) error {
	// 删除驱动客户端
	if err := m.driverMgr.RemoveClient(sessionID); err != nil {
		// 记录错误但继续执行
		fmt.Printf("Warning: failed to remove driver client: %v\n", err)
	}

	// 删除包装器
	delete(m.wrappers, sessionID)

	// 删除会话
	return m.sessionMgr.DeleteSession(sessionID)
}

// CleanupExpiredSessions 清理过期会话
func (m *Manager) CleanupExpiredSessions() int {
	// 清理过期会话
	expiredCount := m.sessionMgr.CleanupExpiredSessions()

	// 清理相关的包装器和客户端
	for sessionID := range m.wrappers {
		if !m.sessionMgr.IsValid(sessionID) {
			delete(m.wrappers, sessionID)
			m.driverMgr.RemoveClient(sessionID) // 忽略错误
		}
	}

	return expiredCount
}
