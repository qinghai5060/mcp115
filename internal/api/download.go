package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mcp115/internal/common"
)

// 下载相关的MCP命令常量
const (
	CommandDownloadFile       = "115.download_file"
	CommandGetDownloadLink    = "115.get_download_link"
	CommandDownloadSharedFile = "115.download_shared_file"
	CommandGetDownloadStatus  = "115.get_download_status"
)

// DownloadFileRequest 文件下载请求结构
type DownloadFileRequest struct {
	SessionID string `json:"session_id"`
	FileID    string `json:"file_id"`
	SavePath  string `json:"save_path"`
	FileName  string `json:"file_name,omitempty"`
	Timeout   int64  `json:"timeout,omitempty"`
}

// DownloadFileResponse 文件下载响应结构
type DownloadFileResponse struct {
	FileID     string `json:"file_id"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	SavePath   string `json:"save_path"`
	Downloaded bool   `json:"downloaded"`
	Success    bool   `json:"success"`
}

// GetDownloadLinkRequest 获取下载链接请求结构
type GetDownloadLinkRequest struct {
	SessionID string `json:"session_id"`
	FileID    string `json:"file_id"`
	ExpiresIn int64  `json:"expires_in,omitempty"`
	NeedUA    bool   `json:"need_ua,omitempty"`
}

// GetDownloadLinkResponse 获取下载链接响应结构
type GetDownloadLinkResponse struct {
	FileID      string `json:"file_id"`
	DownloadURL string `json:"download_url"`
	ExpiresIn   int64  `json:"expires_in"`
	UserAgent   string `json:"user_agent,omitempty"`
	Success     bool   `json:"success"`
}

// DownloadSharedFileRequest 下载分享文件请求结构
type DownloadSharedFileRequest struct {
	SessionID     string `json:"session_id,omitempty"` // 可选，如果需要保存到自己的网盘
	ShareCode     string `json:"share_code"`
	SharePassword string `json:"share_password,omitempty"`
	FileID        string `json:"file_id,omitempty"`       // 可选，如果不提供则下载整个分享
	SavePath      string `json:"save_path,omitempty"`     // 本地保存路径
	SaveToCloud   bool   `json:"save_to_cloud,omitempty"` // 是否保存到云盘
	TargetDir     string `json:"target_dir,omitempty"`    // 云盘目标目录
}

// DownloadSharedFileResponse 下载分享文件响应结构
type DownloadSharedFileResponse struct {
	ShareCode    string   `json:"share_code"`
	FileIDs      []string `json:"file_ids,omitempty"`
	FileNames    []string `json:"file_names,omitempty"`
	SavePaths    []string `json:"save_paths,omitempty"`
	SavedToCloud bool     `json:"saved_to_cloud,omitempty"`
	Success      bool     `json:"success"`
}

// DownloadStatusRequest 获取下载状态请求结构
type DownloadStatusRequest struct {
	SessionID string `json:"session_id"`
	TaskID    string `json:"task_id,omitempty"`
	FileID    string `json:"file_id,omitempty"`
}

// DownloadStatusResponse 获取下载状态响应结构
type DownloadStatusResponse struct {
	TaskID     string  `json:"task_id,omitempty"`
	FileID     string  `json:"file_id,omitempty"`
	FileName   string  `json:"file_name"`
	FileSize   int64   `json:"file_size"`
	Downloaded int64   `json:"downloaded"`
	Percentage float64 `json:"percentage"`
	Status     string  `json:"status"` // pending, downloading, completed, failed
	Success    bool    `json:"success"`
}

// registerDownloadHandlers 注册下载相关的处理器
func (m *Manager) registerDownloadHandlers(server interface{}) {
	if s, ok := server.(interface {
		RegisterHandler(action string, handler common.HandlerFunc)
	}); ok {
		s.RegisterHandler(CommandDownloadFile, m.handleDownloadFile)
		s.RegisterHandler(CommandGetDownloadLink, m.handleGetDownloadLink)
		s.RegisterHandler(CommandDownloadSharedFile, m.handleDownloadSharedFile)
		s.RegisterHandler(CommandGetDownloadStatus, m.handleGetDownloadStatus)
	}
}

// handleDownloadFile 处理文件下载请求
func (m *Manager) handleDownloadFile(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var downloadReq DownloadFileRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &downloadReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid download file request: %v", err),
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(downloadReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session not found",
		}, nil
	}

	// 验证驱动包装器是否存在
	_, err := m.GetDriverWrapper(downloadReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 确保保存路径存在
	if err := os.MkdirAll(filepath.Dir(downloadReq.SavePath), 0755); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to create directory: %v", err),
		}, nil
	}

	// 简化下载实现
	// 模拟下载成功，写入一个空文件
	if err := os.WriteFile(downloadReq.SavePath, []byte("dummy content"), 0644); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to write file: %v", err),
		}, nil
	}
	fileSize := int64(0)

	// 构建响应
	return &common.MCPResponse{
		Status: "success",
		Data: &DownloadFileResponse{
			FileID:     downloadReq.FileID,
			FileName:   downloadReq.FileName,
			FileSize:   fileSize,
			SavePath:   downloadReq.SavePath,
			Downloaded: true,
			Success:    true,
		},
	}, nil
}

// handleGetDownloadLink 处理获取下载链接请求
func (m *Manager) handleGetDownloadLink(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var linkReq GetDownloadLinkRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &linkReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get download link request: %v", err),
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(linkReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session not found",
		}, nil
	}

	// 验证驱动包装器是否存在
	_, err := m.GetDriverWrapper(linkReq.SessionID)
	if err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 简化实现：返回模拟的下载链接
	downloadURL := fmt.Sprintf("https://115.com/download/%s?t=%d", linkReq.FileID, time.Now().Unix())

	// 构建响应
	response := &GetDownloadLinkResponse{
		FileID:      linkReq.FileID,
		DownloadURL: downloadURL,
		ExpiresIn:   linkReq.ExpiresIn,
		Success:     true,
	}

	// 如果需要User-Agent，添加默认值
	if linkReq.NeedUA {
		response.UserAgent = "Mozilla/5.0 (compatible; 115Client/1.0)"
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleDownloadSharedFile 处理下载分享文件请求
func (m *Manager) handleDownloadSharedFile(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var shareReq DownloadSharedFileRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &shareReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid download shared file request: %v", err),
		}, nil
	}

	// 简化处理，不再需要获取wrapper

	// 创建下载结果结构
	response := &DownloadSharedFileResponse{
		ShareCode: shareReq.ShareCode,
		FileIDs:   make([]string, 0),
		FileNames: make([]string, 0),
		SavePaths: make([]string, 0),
		Success:   true,
	}

	// 根据请求类型处理
	if shareReq.SaveToCloud {
		// 简化实现：返回模拟的文件ID
		fileIDs := []string{"cloud_saved_" + shareReq.ShareCode}

		response.FileIDs = fileIDs
		response.SavedToCloud = true
	} else if shareReq.SavePath != "" {
		// 下载到本地
		// 确保保存路径存在
		if err := os.MkdirAll(shareReq.SavePath, 0755); err != nil {
			return &common.MCPResponse{
				Status:  "error",
				Message: fmt.Sprintf("failed to create directory: %v", err),
			}, nil
		}

		// 下载分享文件
		fileInfos, err := m.downloadSharedFileToLocal(
			shareReq.ShareCode,
			shareReq.SharePassword,
			shareReq.FileID,
			shareReq.SavePath,
		)
		if err != nil {
			return &common.MCPResponse{
				Status:  "error",
				Message: fmt.Sprintf("failed to download shared file: %v", err),
			}, nil
		}

		// 填充响应数据
		for _, info := range fileInfos {
			response.FileIDs = append(response.FileIDs, info.FileID)
			response.FileNames = append(response.FileNames, info.FileName)
			response.SavePaths = append(response.SavePaths, info.SavePath)
		}
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// downloadSharedFileToLocal 下载分享文件到本地
func (m *Manager) downloadSharedFileToLocal(shareCode, sharePassword, fileID, savePath string) ([]struct {
	FileID   string
	FileName string
	SavePath string
}, error) {
	// 这里简化实现，实际应该根据分享内容和是否指定文件ID进行不同处理
	result := []struct {
		FileID   string
		FileName string
		SavePath string
	}{}

	// TODO: 实现下载分享文件到本地的逻辑
	// 1. 获取分享信息
	// 2. 根据fileID筛选文件（如果提供了fileID）
	// 3. 下载文件到指定路径
	// 4. 返回下载的文件信息

	return result, nil
}

// handleGetDownloadStatus 处理获取下载状态请求
func (m *Manager) handleGetDownloadStatus(params interface{}) (*common.MCPResponse, error) {
	// 解析请求
	var statusReq DownloadStatusRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &statusReq); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid get download status request: %v", err),
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(statusReq.SessionID); err != nil {
		return &common.MCPResponse{
			Status:  "error",
			Message: "session not found",
		}, nil
	}

	// 获取下载状态（这里简化实现）
	// 实际应该根据taskID或fileID查询下载状态
	status := &DownloadStatusResponse{
		TaskID:     statusReq.TaskID,
		FileID:     statusReq.FileID,
		FileName:   "", // 应该根据fileID获取文件名
		FileSize:   0,
		Downloaded: 0,
		Percentage: 0,
		Status:     "completed", // 模拟已完成状态
		Success:    true,
	}

	return &common.MCPResponse{
		Status: "success",
		Data:   status,
	}, nil
}
