package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/mcp115/internal/driver"
	"github.com/mcp115/internal/mcp"
	"github.com/stretchr/testify/assert"
)

// ExtendedMockDriverClient 扩展的模拟驱动客户端，包含更多文件操作方法
type ExtendedMockDriverClient struct {
	MockDriverClient
	FileUploadResult string // 上传成功返回的文件ID
	FileDownloadURL  string
	FileInfo         *driver.FileInfo
	CreateDirResult  *driver.FileInfo
	DeleteResult     struct {
		Deleted []string
		Failed  []string
	}
}

// UploadFile 模拟文件上传
func (m *ExtendedMockDriverClient) UploadFile(parentID, fileName string, fileData []byte) (string, error) {
	return m.FileUploadResult, nil
}

// QuickUpload 模拟快速上传
func (m *ExtendedMockDriverClient) QuickUpload(parentID, fileName string, fileSize int64, fileMD5 string) (string, error) {
	return m.FileUploadResult, nil
}

// CreateDirectory 模拟创建目录
func (m *ExtendedMockDriverClient) CreateDirectory(parentID, dirName string) (*driver.FileInfo, error) {
	return m.CreateDirResult, nil
}

// GetFileInfo 模拟获取文件信息
func (m *ExtendedMockDriverClient) GetFileInfo(fileID string) (*driver.FileInfo, error) {
	return m.FileInfo, nil
}

// DeleteFiles 模拟删除文件
func (m *ExtendedMockDriverClient) DeleteFiles(fileIDs []string, recursive bool) ([]string, []string, error) {
	return m.DeleteResult.Deleted, m.DeleteResult.Failed, nil
}

// RenameFile 模拟重命名文件
func (m *ExtendedMockDriverClient) RenameFile(fileID, newName string) error {
	return nil
}

// MoveFiles 模拟移动文件
func (m *ExtendedMockDriverClient) MoveFiles(fileIDs []string, targetID string, overwrite bool) ([]string, []string, error) {
	return fileIDs, []string{}, nil
}

// CopyFiles 模拟复制文件
func (m *ExtendedMockDriverClient) CopyFiles(fileIDs []string, targetID string, overwrite bool) ([]string, []string, error) {
	return fileIDs, []string{}, nil
}

// SearchFiles 模拟搜索文件
func (m *ExtendedMockDriverClient) SearchFiles(keyword, parentID, fileType string, page, pageSize int) ([]*driver.FileInfo, error) {
	return m.FilesList, nil
}

// ListSharedFiles 模拟列出分享文件
func (m *ExtendedMockDriverClient) ListSharedFiles(shareCode, password, parentID string, page, pageSize int) ([]*driver.FileInfo, error) {
	return m.FilesList, nil
}

// CreateShare 模拟创建分享
func (m *ExtendedMockDriverClient) CreateShare(fileIDs []string, password string, expireTime, downloadCount int, description string) (*driver.ShareInfo, error) {
	return &driver.ShareInfo{
		ShareID:   "share_123",
		ShareCode: "abcdef",
		ShareURL:  "https://115.com/s/abcdef",
	}, nil
}

// GetShareInfo 模拟获取分享信息
func (m *ExtendedMockDriverClient) GetShareInfo(shareCode string) (*driver.ShareInfo, error) {
	return &driver.ShareInfo{
		ShareID:   "share_123",
		ShareCode: shareCode,
		ShareURL:  "https://115.com/s/" + shareCode,
	}, nil
}

// GetCategories 模拟获取分类
func (m *ExtendedMockDriverClient) GetCategories() ([]*driver.Category, error) {
	return []*driver.Category{
		{
			CategoryID:   "cat_1",
			CategoryName: "视频",
		},
		{
			CategoryID:   "cat_2",
			CategoryName: "图片",
		},
	}, nil
}

// TestHandler_UploadFile 测试文件上传接口
func TestHandler_UploadFile(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{LoginResult: true},
		FileUploadResult: "file_123",
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备上传请求
	uploadReq := UploadFileRequest{
		SessionID:   sessionID,
		ParentID:    "",
		FileName:    "test.txt",
		FileSize:    1024,
		FileData:    "dGVzdCBmaWxlIGRhdGE=", // base64编码的"test file data"
		ChunkIndex:  0,
		ChunkCount:  1,
		IsLastChunk: true,
	}
	reqData, _ := json.Marshal(uploadReq)
	payload := &mcp.MCPPayload{
		Command:    CommandUploadFile,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)

	// 解析响应数据
	var uploadResp UploadFileResponse
	err = json.Unmarshal(response.Data, &uploadResp)
	assert.NoError(t, err)
	assert.Equal(t, "file_123", uploadResp.FileID)
	assert.True(t, uploadResp.Success)
}

// TestHandler_ListFiles 测试列出文件接口
func TestHandler_ListFiles(t *testing.T) {
	// 创建模拟的文件列表数据
	mockFiles := []*driver.FileInfo{
		{
			FileID:      "file_001",
			FileName:    "document.pdf",
			FileSize:    1024000,
			IsDirectory: false,
			ParentID:    "",
			ModifyTime:  time.Now().Unix(),
			CreateTime:  time.Now().Unix(),
			FileMD5:     "md5_123",
			FileType:    "pdf",
		},
		{
			FileID:      "dir_001",
			FileName:    "图片",
			FileSize:    0,
			IsDirectory: true,
			ParentID:    "",
			ModifyTime:  time.Now().Unix(),
			CreateTime:  time.Now().Unix(),
		},
	}

	// 创建模拟的驱动客户端和管理器
	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{
			LoginResult: true,
			FilesList:   mockFiles,
		},
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备列出文件请求
	listReq := ListFilesRequest{
		SessionID: sessionID,
		ParentID:  "",
		Page:      1,
		PageSize:  50,
		SortBy:    "modify_time",
		SortOrder: "desc",
	}
	reqData, _ := json.Marshal(listReq)
	payload := &mcp.MCPPayload{
		Command:    CommandListFiles,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)

	// 解析响应数据
	var listResp ListFilesResponse
	err = json.Unmarshal(response.Data, &listResp)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(listResp.Files))
	assert.Equal(t, "document.pdf", listResp.Files[0].FileName)
	assert.Equal(t, "图片", listResp.Files[1].FileName)
	assert.True(t, listResp.Success)
}

// TestHandler_CreateDirectory 测试创建目录接口
func TestHandler_CreateDirectory(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockDirInfo := &driver.FileInfo{
		FileID:      "new_dir_123",
		FileName:    "新目录",
		ParentID:    "",
		IsDirectory: true,
		CreateTime:  time.Now().Unix(),
	}

	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{LoginResult: true},
		CreateDirResult:  mockDirInfo,
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备创建目录请求
	createReq := CreateDirectoryRequest{
		SessionID: sessionID,
		ParentID:  "",
		DirName:   "新目录",
	}
	reqData, _ := json.Marshal(createReq)
	payload := &mcp.MCPPayload{
		Command:    CommandCreateDirectory,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)

	// 解析响应数据
	var createResp CreateDirectoryResponse
	err = json.Unmarshal(response.Data, &createResp)
	assert.NoError(t, err)
	assert.Equal(t, "new_dir_123", createResp.DirID)
	assert.Equal(t, "新目录", createResp.DirName)
	assert.True(t, createResp.Success)
}

// TestHandler_DeleteFiles 测试删除文件接口
func TestHandler_DeleteFiles(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{LoginResult: true},
	}
	mockClient.DeleteResult.Deleted = []string{"file_001", "file_002"}
	mockClient.DeleteResult.Failed = []string{"file_003"}

	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备删除文件请求
	deleteReq := DeleteFilesRequest{
		SessionID: sessionID,
		FileIDs:   []string{"file_001", "file_002", "file_003"},
		Recursive: true,
	}
	reqData, _ := json.Marshal(deleteReq)
	payload := &mcp.MCPPayload{
		Command:    CommandDeleteFiles,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success) // 即使有部分失败，整体请求也被视为成功，只是标记了失败的文件ID

	// 解析响应数据
	var deleteResp DeleteFilesResponse
	err = json.Unmarshal(response.Data, &deleteResp)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(deleteResp.DeletedIDs))
	assert.Equal(t, 1, len(deleteResp.FailedIDs))
	assert.False(t, deleteResp.Success) // 因为有失败项，所以Success应该是false
}

// TestHandler_GetUserInfo 测试获取用户信息接口
func TestHandler_GetUserInfo(t *testing.T) {
	// 创建模拟的用户信息
	mockUserInfo := &driver.UserInfo{
		UID:        "123456",
		Username:   "test_user",
		Nickname:   "测试用户",
		AvatarURL:  "https://example.com/avatar.jpg",
		Email:      "test@example.com",
		IsVIP:      true,
		VipExpire:  time.Now().Add(30 * 24 * time.Hour).Unix(), // 30天后过期
		MemberType: 1,
	}

	// 创建模拟的驱动客户端和管理器
	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{
			LoginResult: true,
			UserInfo:    mockUserInfo,
		},
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建会话
	sessionID := "test_session"
	_, err := manager.CreateSession(mockClient)
	assert.NoError(t, err)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 准备获取用户信息请求
	infoReq := struct {
		SessionID string `json:"session_id"`
	}{
		SessionID: sessionID,
	}
	reqData, _ := json.Marshal(infoReq)
	payload := &mcp.MCPPayload{
		Command:    CommandGetUserInfo,
		Parameters: reqData,
	}

	// 执行处理器
	response, err := server.HandleRequest(payload)
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.True(t, response.Success)

	// 解析响应数据
	var userInfoResp GetUserInfoResponse
	err = json.Unmarshal(response.Data, &userInfoResp)
	assert.NoError(t, err)
	assert.Equal(t, "test_user", userInfoResp.UserInfo.Username)
	assert.Equal(t, "测试用户", userInfoResp.UserInfo.Nickname)
	assert.True(t, userInfoResp.UserInfo.IsVIP)
	assert.True(t, userInfoResp.Success)
}

// TestIntegration_MCPHandler 测试MCP处理器与HTTP服务器集成
func TestIntegration_MCPHandler(t *testing.T) {
	// 创建模拟的驱动客户端和管理器
	mockClient := &ExtendedMockDriverClient{
		MockDriverClient: MockDriverClient{LoginResult: true},
	}
	mockDriverMgr := &MockDriverManager{MockClient: mockClient}

	// 创建API管理器
	manager := NewManager(mockDriverMgr)

	// 创建MCP服务器并注册处理器
	server := mcp.NewServer()
	manager.RegisterHandlers(server)

	// 创建HTTP处理器
	httpHandler := mcp.NewHTTPHandler(server)

	// 创建测试服务器
	testServer := httptest.NewServer(httpHandler)
	defer testServer.Close()

	// 准备登录请求
	loginReq := LoginRequest{
		Username: "test_user",
		Password: "test_password",
	}
	reqBody, _ := json.Marshal(map[string]interface{}{
		"command":    CommandLogin,
		"parameters": loginReq,
	})

	// 发送HTTP请求
	resp, err := http.Post(testServer.URL, "application/json", nil)
	assert.NoError(t, err)
	assert.NotNil(t, resp)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
}
