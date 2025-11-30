package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/mcp115/internal/driver"
	"github.com/mcp115/internal/mcp"
	"github.com/stretchr/testify/assert"
)

// MockDriverClient 模拟的驱动客户端，用于测试
type MockDriverClient struct {
	LoginResult   bool
	LoginError    error
	UserInfo      *driver.UserInfo
	SpaceInfo     *driver.SpaceInfo
	FilesList     []*driver.FileInfo
}

// Login 模拟登录方法
func (m *MockDriverClient) Login(username, password string) (bool, error) {
	return m.LoginResult, m.LoginError
}

// GetUserInfo 模拟获取用户信息
func (m *MockDriverClient) GetUserInfo() (*driver.UserInfo, error) {
	return m.UserInfo, nil
}

// GetSpaceInfo 模拟获取空间信息
func (m *MockDriverClient) GetSpaceInfo() (*driver.SpaceInfo, error) {
	return m.SpaceInfo, nil
}

// ListFiles 模拟列出文件
func (m *MockDriverClient) ListFiles(parentID string, page, pageSize int, sortBy, sortOrder string) ([]*driver.FileInfo, error) {
	return m.FilesList, nil
}

// CreateClient 模拟创建客户端
func (m *MockDriverClient) CreateClient() (driver.Client, error) {
	return m, nil
}

// Close 模拟关闭客户端
func (m *MockDriverClient) Close() error {
	return nil
}

// MockDriverManager 模拟的驱动管理器
type MockDriverManager struct {
	MockClient *MockDriverClient
}

// CreateClient 模拟创建客户端
func (m *MockDriverManager) CreateClient() (driver.Client, error) {
	return m.MockClient, nil
}

// Close 模拟关闭
func (m *MockDriverManager) Close() error {
	return nil
}

// TestManager_CreateAndGetDriverWrapper 测试创建和获取驱动包装器
func TestManager_CreateAndGetDriverWrapper(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &MockDriverClient{
		LoginResult: true,
		UserInfo: &driver.UserInfo{
			UID:      "123456",
			Username: "test_user",
			Nickname: "测试用户",
		},
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话并获取驱动包装器
	sessionID := "test_session"
	wrapper, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)
	assert.NotNil(t, wrapper)

	// 验证可以通过会话ID获取驱动包装器
	retrievedWrapper, err := manager.GetDriverWrapper(sessionID)
	assert.NoError(t, err)
	assert.NotNil(t, retrievedWrapper)
	assert.Equal(t, wrapper, retrievedWrapper)
}

// TestManager_ValidateSession 测试验证会话
func TestManager_ValidateSession(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &MockDriverClient{LoginResult: true}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 测试验证有效的会话
	err = manager.ValidateSession(sessionID)
	assert.NoError(t, err)

	// 测试验证无效的会话
	err = manager.ValidateSession("invalid_session")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid or expired session")
}

// TestManager_CleanupExpiredSessions 测试清理过期会话
func TestManager_CleanupExpiredSessions(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &MockDriverClient{LoginResult: true}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器，设置较短的会话过期时间用于测试
	manager := &Manager{
		driverMgr:       mockDriverMgr,
		sessions:        make(map[string]*Session),
		sessionTimeout:  1 * time.Second, // 1秒过期
		sessionMutex:    nil,
	}

	// 创建会话
	sessionID := "test_session"
	session := &Session{
		Client:     mockClient,
		CreatedAt:  time.Now().Add(-2 * time.Second), // 2秒前创建，已过期
		LastActive: time.Now().Add(-2 * time.Second),
	}
	manager.sessions[sessionID] = session

	// 运行清理
	manager.cleanupExpiredSessions()

	// 验证会话已被清理
	_, exists := manager.sessions[sessionID]
	assert.False(t, exists)
}

// TestHandler_Login 测试登录处理
func TestHandler_Login(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &MockDriverClient{LoginResult: true}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备登录请求
	loginReq := LoginRequest{
		Username: "test_user",
		Password: "test_password",
	}
	reqData, _ := json.Marshal(loginReq)
	payload := &mcp.MCPPayload{
		Command:    CommandLogin,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)
	assert.NotEmpty(t, response.Data)

	// 解析响应数据，验证包含会话ID
	var loginResp LoginResponse
	err = json.Unmarshal(response.Data, &loginResp)
	assert.NoError(t, err)
	assert.NotEmpty(t, loginResp.SessionID)
	assert.True(t, loginResp.Success)
}

// TestHandler_Login_Failed 测试登录失败场景
func TestHandler_Login_Failed(t *testing.T) {
	// 创建模拟的驱动客户端和管理器，设置登录失败
	mockClient := &MockDriverClient{
		LoginResult: false,
		LoginError:  &driver.LoginError{Message: "登录失败"},
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备登录请求
	loginReq := LoginRequest{
		Username: "test_user",
		Password: "wrong_password",
	}
	reqData, _ := json.Marshal(loginReq)
	payload := &mcp.MCPPayload{
		Command:    CommandLogin,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.False(t, response.Success)
	assert.NotEmpty(t, response.Error)
}

// TestHandler_Logout 测试登出处理
func TestHandler_Logout(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &MockDriverClient{LoginResult: true}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 先创建一个会话用于测试登出
	sessionID, err := manager.CreateSessionID()
	assert.NoError(t, err)

	// 将会话添加到管理器
	manager.sessions[sessionID] = &Session{
		Client:     mockClient,
		CreatedAt:  time.Now(),
		LastActive: time.Now(),
	}

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备登出请求
	logoutReq := LogoutRequest{
		SessionID: sessionID,
	}
	reqData, _ := json.Marshal(logoutReq)
	payload := &mcp.MCPPayload{
		Command:    CommandLogout,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)

	// 验证会话已被移除
	_, exists := manager.sessions[sessionID]
	assert.False(t, exists)
}
