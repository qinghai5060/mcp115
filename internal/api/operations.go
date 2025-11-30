package api

import (
	"encoding/json"
	"fmt"

	"github.com/mcp115/internal/common"
)

// 其他115driver功能相关的MCP命令常量
const (
	CommandCreateDirectory = "115.create_directory"
	CommandDeleteFiles     = "115.delete_files"
	CommandRenameFile      = "115.rename_file"
	CommandMoveFiles       = "115.move_files"
	CommandCopyFiles       = "115.copy_files"
	CommandGetUserInfo     = "115.get_user_info"
	CommandGetSpaceInfo    = "115.get_space_info"
	CommandGetCategories   = "115.get_categories"
	CommandCreateShare     = "115.create_share"
	CommandGetShareInfo    = "115.get_share_info"
)

// CreateDirectoryRequest 创建目录请求结构
type CreateDirectoryRequest struct {
	SessionID string `json:"session_id"`
	ParentID  string `json:"parent_id,omitempty"` // 父目录ID，默认根目录
	DirName   string `json:"dir_name"`            // 目录名称
}

// CreateDirectoryResponse 创建目录响应结构
type CreateDirectoryResponse struct {
	DirID      string `json:"dir_id"`
	ParentID   string `json:"parent_id"`
	DirName    string `json:"dir_name"`
	CreateTime int64  `json:"create_time"`
	Success    bool   `json:"success"`
}

// DeleteFilesRequest 删除文件/目录请求结构
type DeleteFilesRequest struct {
	SessionID string   `json:"session_id"`
	FileIDs   []string `json:"file_ids"`            // 要删除的文件/目录ID列表
	Recursive bool     `json:"recursive,omitempty"` // 是否递归删除子目录内容
}

// DeleteFilesResponse 删除文件/目录响应结构
type DeleteFilesResponse struct {
	Success    bool     `json:"success"`
	DeletedIDs []string `json:"deleted_ids,omitempty"`
	FailedIDs  []string `json:"failed_ids,omitempty"`
}

// RenameFileRequest 重命名文件/目录请求结构
type RenameFileRequest struct {
	SessionID string `json:"session_id"`
	FileID    string `json:"file_id"`
	NewName   string `json:"new_name"`
}

// RenameFileResponse 重命名文件/目录响应结构
type RenameFileResponse struct {
	FileID  string `json:"file_id"`
	OldName string `json:"old_name,omitempty"`
	NewName string `json:"new_name"`
	Success bool   `json:"success"`
}

// MoveFilesRequest 移动文件/目录请求结构
type MoveFilesRequest struct {
	SessionID string   `json:"session_id"`
	FileIDs   []string `json:"file_ids"`            // 要移动的文件/目录ID列表
	TargetID  string   `json:"target_id"`           // 目标目录ID
	Overwrite bool     `json:"overwrite,omitempty"` // 是否覆盖同名文件
}

// MoveFilesResponse 移动文件/目录响应结构
type MoveFilesResponse struct {
	Success   bool     `json:"success"`
	MovedIDs  []string `json:"moved_ids,omitempty"`
	FailedIDs []string `json:"failed_ids,omitempty"`
	TargetID  string   `json:"target_id"`
}

// CopyFilesRequest 复制文件/目录请求结构
type CopyFilesRequest struct {
	SessionID string   `json:"session_id"`
	FileIDs   []string `json:"file_ids"`            // 要复制的文件/目录ID列表
	TargetID  string   `json:"target_id"`           // 目标目录ID
	Overwrite bool     `json:"overwrite,omitempty"` // 是否覆盖同名文件
}

// CopyFilesResponse 复制文件/目录响应结构
type CopyFilesResponse struct {
	Success   bool     `json:"success"`
	CopiedIDs []string `json:"copied_ids,omitempty"`
	FailedIDs []string `json:"failed_ids,omitempty"`
	TargetID  string   `json:"target_id"`
}

// 使用driver_wrapper.go中定义的UserInfo类型

// GetUserInfoResponse 获取用户信息响应结构
type GetUserInfoResponse struct {
	UserInfo UserInfo `json:"user_info"`
	Success  bool     `json:"success"`
}

// SpaceInfo 空间信息结构
type SpaceInfo struct {
	TotalSpace    int64 `json:"total_space"`    // 总空间（字节）
	UsedSpace     int64 `json:"used_space"`     // 已用空间（字节）
	FreeSpace     int64 `json:"free_space"`     // 剩余空间（字节）
	VideoSpace    int64 `json:"video_space"`    // 视频空间（字节）
	AudioSpace    int64 `json:"audio_space"`    // 音频空间（字节）
	ImageSpace    int64 `json:"image_space"`    // 图片空间（字节）
	DocumentSpace int64 `json:"document_space"` // 文档空间（字节）
	OthersSpace   int64 `json:"others_space"`   // 其他文件空间（字节）
}

// GetSpaceInfoResponse 获取空间信息响应结构
type GetSpaceInfoResponse struct {
	SpaceInfo SpaceInfo `json:"space_info"`
	Success   bool      `json:"success"`
}

// Category 分类信息结构
type Category struct {
	CategoryID   string `json:"category_id"`
	CategoryName string `json:"category_name"`
	Icon         string `json:"icon,omitempty"`
	Description  string `json:"description,omitempty"`
}

// GetCategoriesResponse 获取分类信息响应结构
type GetCategoriesResponse struct {
	Categories []Category `json:"categories"`
	Success    bool       `json:"success"`
}

// CreateShareRequest 创建分享请求结构
type CreateShareRequest struct {
	SessionID     string   `json:"session_id"`
	FileIDs       []string `json:"file_ids"`                 // 要分享的文件/目录ID列表
	Password      string   `json:"password,omitempty"`       // 分享密码，可选
	ExpireTime    int      `json:"expire_time,omitempty"`    // 过期时间（小时），0或不填表示永久
	DownloadCount int      `json:"download_count,omitempty"` // 最大下载次数，0或不填表示不限制
	Description   string   `json:"description,omitempty"`    // 分享描述
}

// ShareInfo 分享信息结构
type ShareInfo struct {
	ShareID       string     `json:"share_id"`
	ShareCode     string     `json:"share_code"`
	ShareURL      string     `json:"share_url"`
	Password      string     `json:"password,omitempty"`
	CreateTime    int64      `json:"create_time"`
	ExpireTime    int64      `json:"expire_time,omitempty"`
	DownloadCount int        `json:"download_count,omitempty"`
	MaxDownload   int        `json:"max_download,omitempty"`
	Description   string     `json:"description,omitempty"`
	Files         []FileInfo `json:"files,omitempty"`
}

// CreateShareResponse 创建分享响应结构
type CreateShareResponse struct {
	ShareInfo ShareInfo `json:"share_info"`
	Success   bool      `json:"success"`
}

// GetShareInfoRequest 获取分享信息请求结构
type GetShareInfoRequest struct {
	SessionID string `json:"session_id"`
	ShareCode string `json:"share_code"`
}

// GetShareInfoResponse 获取分享信息响应结构
type GetShareInfoResponse struct {
	ShareInfo ShareInfo `json:"share_info"`
	Success   bool      `json:"success"`
}

// registerOperationsHandlers 注册其他操作相关的处理器
func (m *Manager) registerOperationsHandlers(server interface{}) {
	if s, ok := server.(interface {
		RegisterHandler(action string, handler func(params interface{}) (interface{}, error))
	}); ok {
		s.RegisterHandler(CommandCreateDirectory, m.handleCreateDirectory)
		s.RegisterHandler(CommandDeleteFiles, m.handleDeleteFiles)
		s.RegisterHandler(CommandRenameFile, m.handleRenameFile)
		s.RegisterHandler(CommandMoveFiles, m.handleMoveFiles)
		s.RegisterHandler(CommandCopyFiles, m.handleCopyFiles)
		s.RegisterHandler(CommandGetUserInfo, m.handleGetUserInfo)
		s.RegisterHandler(CommandGetSpaceInfo, m.handleGetSpaceInfo)
		s.RegisterHandler(CommandGetCategories, m.handleGetCategories)
		s.RegisterHandler(CommandCreateShare, m.handleCreateShare)
		s.RegisterHandler(CommandGetShareInfo, m.handleGetShareInfo)
	}
}

// handleCreateDirectory 处理创建目录请求
func (m *Manager) handleCreateDirectory(params interface{}) (interface{}, error) {
	// 解析请求
	var createReq CreateDirectoryRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &createReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid create directory request: %v", err),
		}, nil
	}

	// 验证必填字段
	if createReq.SessionID == "" || createReq.DirName == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and dir_name are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(createReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(createReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的目录创建结果
	response := &CreateDirectoryResponse{
		DirID:      "mock_dir_id",
		ParentID:   createReq.ParentID,
		DirName:    createReq.DirName,
		CreateTime: 1700000000,
		Success:    true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleDeleteFiles 处理删除文件/目录请求
func (m *Manager) handleDeleteFiles(params interface{}) (interface{}, error) {
	// 解析请求
	var deleteReq DeleteFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &deleteReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid delete files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if deleteReq.SessionID == "" || len(deleteReq.FileIDs) == 0 {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and file_ids are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(deleteReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(deleteReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的删除结果
	response := &DeleteFilesResponse{
		Success:    true,
		DeletedIDs: deleteReq.FileIDs,
		FailedIDs:  []string{},
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleRenameFile 处理重命名文件/目录请求
func (m *Manager) handleRenameFile(params interface{}) (interface{}, error) {
	// 解析请求
	var renameReq RenameFileRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &renameReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid rename file request: %v", err),
		}, nil
	}

	// 验证必填字段
	if renameReq.SessionID == "" || renameReq.FileID == "" || renameReq.NewName == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id, file_id and new_name are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(renameReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(renameReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的重命名结果
	response := &RenameFileResponse{
		FileID:  renameReq.FileID,
		OldName: "old_file_name.txt",
		NewName: renameReq.NewName,
		Success: true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleMoveFiles 处理移动文件/目录请求
func (m *Manager) handleMoveFiles(params interface{}) (interface{}, error) {
	// 解析请求
	var moveReq MoveFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &moveReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid move files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if moveReq.SessionID == "" || len(moveReq.FileIDs) == 0 || moveReq.TargetID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id, file_ids and target_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(moveReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(moveReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的移动结果
	response := &MoveFilesResponse{
		Success:   true,
		MovedIDs:  moveReq.FileIDs,
		FailedIDs: []string{},
		TargetID:  moveReq.TargetID,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleCopyFiles 处理复制文件/目录请求
func (m *Manager) handleCopyFiles(params interface{}) (interface{}, error) {
	// 解析请求
	var copyReq CopyFilesRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &copyReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid copy files request: %v", err),
		}, nil
	}

	// 验证必填字段
	if copyReq.SessionID == "" || len(copyReq.FileIDs) == 0 || copyReq.TargetID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id, file_ids and target_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(copyReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(copyReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的复制结果
	response := &CopyFilesResponse{
		Success:   true,
		CopiedIDs: copyReq.FileIDs,
		FailedIDs: []string{},
		TargetID:  copyReq.TargetID,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetUserInfo 处理获取用户信息请求
func (m *Manager) handleGetUserInfo(params interface{}) (interface{}, error) {
	// 解析请求
	var infoReq struct {
		SessionID string `json:"session_id"`
	}
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &infoReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get user info request: %v", err),
		}, nil
	}

	// 验证必填字段
	if infoReq.SessionID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id is required",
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

	// 简化实现：返回模拟的用户信息
	// 构建模拟的用户信息
	info := UserInfo{
		UID: "10001",
	}

	// 构建响应
	response := &GetUserInfoResponse{
		UserInfo: info,
		Success:  true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetSpaceInfo 处理获取空间信息请求
func (m *Manager) handleGetSpaceInfo(params interface{}) (interface{}, error) {
	// 解析请求
	var infoReq struct {
		SessionID string `json:"session_id"`
	}
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &infoReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get space info request: %v", err),
		}, nil
	}

	// 验证必填字段
	if infoReq.SessionID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id is required",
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

	// 简化实现：返回模拟的空间信息
	// 构建模拟的空间信息
	responseSpaceInfo := SpaceInfo{
		TotalSpace:    1000000000,
		UsedSpace:     500000000,
		FreeSpace:     500000000,
		VideoSpace:    200000000,
		AudioSpace:    50000000,
		ImageSpace:    100000000,
		DocumentSpace: 50000000,
		OthersSpace:   100000000,
	}

	// 构建响应
	response := &GetSpaceInfoResponse{
		SpaceInfo: responseSpaceInfo,
		Success:   true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetCategories 处理获取分类信息请求
func (m *Manager) handleGetCategories(params interface{}) (interface{}, error) {
	// 解析请求
	var categoriesReq struct {
		SessionID string `json:"session_id"`
	}
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &categoriesReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get categories request: %v", err),
		}, nil
	}

	// 验证必填字段
	if categoriesReq.SessionID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id is required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(categoriesReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(categoriesReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的分类信息

	// 构建模拟的分类信息
	responseCategories := []Category{
		{
			CategoryID:   "cat1",
			CategoryName: "视频",
			Icon:         "http://example.com/icon/video.png",
			Description:  "视频文件",
		},
		{
			CategoryID:   "cat2",
			CategoryName: "音频",
			Icon:         "http://example.com/icon/audio.png",
			Description:  "音频文件",
		},
		{
			CategoryID:   "cat3",
			CategoryName: "图片",
			Icon:         "http://example.com/icon/image.png",
			Description:  "图片文件",
		},
	}

	// 构建响应
	response := &GetCategoriesResponse{
		Categories: responseCategories,
		Success:    true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleCreateShare 处理创建分享请求
func (m *Manager) handleCreateShare(params interface{}) (interface{}, error) {
	// 解析请求
	var createShareReq struct {
		SessionID  string `json:"session_id"`
		FileID     string `json:"file_id"`
		ShareType  string `json:"share_type"`
		Password   string `json:"password,omitempty"`
		ExpireDays int    `json:"expire_days,omitempty"`
	}
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &createShareReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid create share request: %v", err),
		}, nil
	}

	// 验证必填字段
	if createShareReq.SessionID == "" || createShareReq.FileID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and file_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(createShareReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(createShareReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的分享信息
	// 构建模拟的分享信息
	responseShareInfo := ShareInfo{
		ShareID:    "share123",
		ShareURL:   "http://example.com/share/share123",
		ShareCode:  "abc123",
		CreateTime: 1700000000,
		ExpireTime: 1707000000,
	}

	// 构建响应
	response := &CreateShareResponse{
		ShareInfo: responseShareInfo,
		Success:   true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetShareInfo 处理获取分享信息请求
func (m *Manager) handleGetShareInfo(params interface{}) (interface{}, error) {
	// 解析请求
	var getShareInfoReq struct {
		SessionID string `json:"session_id"`
		ShareID   string `json:"share_id"`
	}
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &getShareInfoReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get share info request: %v", err),
		}, nil
	}

	// 验证必填字段
	if getShareInfoReq.SessionID == "" || getShareInfoReq.ShareID == "" {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session_id and share_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(getShareInfoReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 获取驱动包装器
	_, err := m.GetDriverWrapper(getShareInfoReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的分享信息
	responseShareInfo := ShareInfo{
		ShareID:    getShareInfoReq.ShareID,
		ShareURL:   "http://example.com/share/" + getShareInfoReq.ShareID,
		ShareCode:  "def456",
		CreateTime: 1700000000,
		ExpireTime: 1707000000,
	}

	// 构建响应
	response := &GetShareInfoResponse{
		ShareInfo: responseShareInfo,
		Success:   true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}
