package api

import (
	"encoding/json"
	"fmt"
	"time"
	"github.com/mcp115/internal/common"
)

// 文件列表和查询相关的MCP命令常量
const (
	CommandListFiles        = "115.list_files"
	CommandSearchFiles      = "115.search_files"
	CommandGetFileInfo      = "115.get_file_info"
	CommandGetFileList      = "115.get_file_list"
	CommandGetDirFiles      = "115.get_dir_files"
	CommandListSharedFiles  = "115.list_shared_files"
)

// ListFilesRequest 列出文件请求结构
type ListFilesRequest struct {
	SessionID  string `json:"session_id"`
	ParentID   string `json:"parent_id,omitempty"` // 父目录ID，默认根目录
	Page       int    `json:"page,omitempty"`      // 页码，默认1
	PageSize   int    `json:"page_size,omitempty"` // 每页大小，默认50
	SortBy     string `json:"sort_by,omitempty"`   // 排序字段: name, size, modify_time
	SortOrder  string `json:"sort_order,omitempty"` // 排序顺序: asc, desc
}

// 使用driver_wrapper.go中定义的FileInfo类型

// ListFilesResponse 列出文件响应结构
type ListFilesResponse struct {
	Files       []FileInfo `json:"files"`
	Total       int        `json:"total"`
	Page        int        `json:"page"`
	PageSize    int        `json:"page_size"`
	ParentID    string     `json:"parent_id"`
	ParentName  string     `json:"parent_name,omitempty"`
	HasMore     bool       `json:"has_more"`
	Success     bool       `json:"success"`
}

// SearchFilesRequest 搜索文件请求结构
type SearchFilesRequest struct {
	SessionID   string `json:"session_id"`
	Keyword     string `json:"keyword"`
	ParentID    string `json:"parent_id,omitempty"` // 可选，在指定目录下搜索
	FileType    string `json:"file_type,omitempty"` // 可选，文件类型过滤
	Page        int    `json:"page,omitempty"`
	PageSize    int    `json:"page_size,omitempty"`
	SortBy      string `json:"sort_by,omitempty"`
	SortOrder   string `json:"sort_order,omitempty"`
}

// SearchFilesResponse 搜索文件响应结构
type SearchFilesResponse struct {
	Files       []FileInfo `json:"files"`
	Total       int        `json:"total"`
	Keyword     string     `json:"keyword"`
	Page        int        `json:"page"`
	PageSize    int        `json:"page_size"`
	HasMore     bool       `json:"has_more"`
	Success     bool       `json:"success"`
}

// GetFileInfoRequest 获取文件信息请求结构
type GetFileInfoRequest struct {
	SessionID   string `json:"session_id"`
	FileID      string `json:"file_id"`
}

// GetFileInfoResponse 获取文件信息响应结构
type GetFileInfoResponse struct {
	FileInfo    FileInfo `json:"file_info"`
	Success     bool     `json:"success"`
}

// GetFileListRequest 批量获取文件信息请求结构
type GetFileListRequest struct {
	SessionID   string   `json:"session_id"`
	FileIDs     []string `json:"file_ids"`
}

// GetFileListResponse 批量获取文件信息响应结构
type GetFileListResponse struct {
	Files       []FileInfo `json:"files"`
	Success     bool       `json:"success"`
}

// ListSharedFilesRequest 列出分享文件请求结构
type ListSharedFilesRequest struct {
	SessionID    string `json:"session_id,omitempty"` // 可选，登录状态下可获取更多信息
	ShareCode    string `json:"share_code"`
	SharePassword string `json:"share_password,omitempty"`
	ParentID     string `json:"parent_id,omitempty"` // 可选，分享中的子目录ID
	Page         int    `json:"page,omitempty"`
	PageSize     int    `json:"page_size,omitempty"`
}

// ListSharedFilesResponse 列出分享文件响应结构
type ListSharedFilesResponse struct {
	Files       []FileInfo `json:"files"`
	Total       int        `json:"total"`
	ShareCode   string     `json:"share_code"`
	ParentID    string     `json:"parent_id,omitempty"`
	Page        int        `json:"page"`
	PageSize    int        `json:"page_size"`
	HasMore     bool       `json:"has_more"`
	Success     bool       `json:"success"`
}

// registerListHandlers 注册文件列表和查询相关的处理器
func (m *Manager) registerListHandlers(server interface{}) {
	if s, ok := server.(interface{
		RegisterHandler(action string, handler common.HandlerFunc)
	}); ok {
		s.RegisterHandler(CommandListFiles, m.handleListFiles)
		s.RegisterHandler(CommandSearchFiles, m.handleSearchFiles)
		s.RegisterHandler(CommandGetFileInfo, m.handleGetFileInfo)
		s.RegisterHandler(CommandGetFileList, m.handleGetFileList)
		s.RegisterHandler(CommandGetDirFiles, m.handleGetDirFiles)
	}
}

// handleListFiles 处理列出文件请求
func (m *Manager) handleListFiles(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var listReq ListFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &listReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid list files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if listReq.SessionID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id is required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(listReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 设置默认值
	if listReq.Page <= 0 {
		listReq.Page = 1
	}
	if listReq.PageSize <= 0 || listReq.PageSize > 100 {
		listReq.PageSize = 50
	}
	if listReq.SortBy == "" {
		listReq.SortBy = "modify_time"
	}
	if listReq.SortOrder == "" {
		listReq.SortOrder = "desc"
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(listReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的文件列表
	files := []FileInfo{
		{
			FileID:     "file_1",
			Name:       "test_file1.txt",
			Size:       1024,
			CreateTime: time.Now().Unix(),
			UpdateTime: time.Now().Unix(),
			CategoryID: listReq.ParentID,
			IsDir:      false,
		},
		{
			FileID:     "file_2",
			Name:       "test_file2.jpg",
			Size:       2048,
			CreateTime: time.Now().Unix(),
			UpdateTime: time.Now().Unix(),
			CategoryID: listReq.ParentID,
			IsDir:      false,
		},
	}

	// 文件列表已在正确格式中，无需转换

	// 计算总数
	total := len(files)

	// 构建响应
	response := &ListFilesResponse{
		Files:    files,
		Total:    total,
		Page:     listReq.Page,
		PageSize: listReq.PageSize,
		ParentID: listReq.ParentID,
		Success:  true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleSearchFiles 处理搜索文件请求
func (m *Manager) handleSearchFiles(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var searchReq SearchFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &searchReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid search files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if searchReq.SessionID == "" || searchReq.Keyword == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and keyword are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(searchReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 设置默认值
	if searchReq.Page <= 0 {
		searchReq.Page = 1
	}
	if searchReq.PageSize <= 0 || searchReq.PageSize > 100 {
		searchReq.PageSize = 50
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(searchReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的搜索结果
	files := []FileInfo{
		{
			FileID:     "search_file_1",
			Name:       "search_result.txt",
			Size:       1024,
			CreateTime: 0,
			UpdateTime: 0,
			CategoryID: "0",
			IsDir:      false,
		},
	}

	// 文件列表已在正确格式中，无需转换

	// 计算总数
	total := len(files)

	response := &SearchFilesResponse{
		Files:    files,
		Total:    total,
		Keyword:  searchReq.Keyword,
		Page:     searchReq.Page,
		PageSize: searchReq.PageSize,
		Success:  true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetFileInfo 处理获取文件信息请求
func (m *Manager) handleGetFileInfo(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var infoReq GetFileInfoRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &infoReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get file info request: %v", err),
		}, nil
	}

	// 验证必填字段
	if infoReq.SessionID == "" || infoReq.FileID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and file_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(infoReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(infoReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的文件信息
	info := FileInfo{
		FileID:     infoReq.FileID,
		Name:       "mock_file.txt",
		Size:       1024,
		CreateTime: 0,
		UpdateTime: 0,
		CategoryID: "0",
		IsDir:      false,
	}
// 构建响应
	response := &GetFileInfoResponse{
		FileInfo: info,
		Success:  true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetFileList 处理批量获取文件信息请求
func (m *Manager) handleGetFileList(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var listReq GetFileListRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &listReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get file list request: %v", err),
		}, nil
	}

	// 验证必填字段
	if listReq.SessionID == "" || len(listReq.FileIDs) == 0 {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and file_ids are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(listReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(listReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的文件列表
	files := []FileInfo{
		{
			FileID:     listReq.FileIDs[0],
			Name:       "batch_file.txt",
			Size:       1024,
			CreateTime: 0,
			UpdateTime: 0,
			CategoryID: "0",
			IsDir:      false,
		},
	}

	// 构建响应
	response := &GetFileListResponse{
		Files:   files,
		Success: true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetDirFiles 处理获取目录文件列表请求
func (m *Manager) handleGetDirFiles(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var dirReq ListFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &dirReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid directory files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if dirReq.SessionID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id is required",
		}, nil
	}

	// 复制handleListFiles的实现
	_, err := m.GetDriverWrapper(dirReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的文件列表
	files := []FileInfo{
		{
			FileID:     "dir_file_1",
			Name:       "dir_file1.txt",
			Size:       1024,
			CreateTime: time.Now().Unix(),
			UpdateTime: time.Now().Unix(),
			CategoryID: dirReq.ParentID,
			IsDir:      false,
		},
	}

	total := len(files)
	response := &ListFilesResponse{
		Files:    files,
		Total:    total,
		Page:     dirReq.Page,
		PageSize: dirReq.PageSize,
		ParentID: dirReq.ParentID,
		Success:  true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}
