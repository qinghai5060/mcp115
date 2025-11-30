package api

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// 在api包内部定义所需的类型，避免循环导入
type HandlerFunc func(params interface{}) (interface{}, error)

// 上传相关的MCP命令常量
const (
	CommandUploadFile      = "UploadFile"
	CommandQuickUpload     = "QuickUpload"
	CommandGetUploadStatus = "GetUploadStatus"
	CommandCreateUploadTask = "CreateUploadTask"
	CommandUploadByChunk   = "UploadByChunk"
)

// UploadFileRequest 上传文件请求
type UploadFileRequest struct {
	SessionID  string `json:"session_id"`
	LocalPath  string `json:"local_path"`
	RemoteDir  string `json:"remote_dir"`
	Overwrite  bool   `json:"overwrite,omitempty"`
	AutoRename bool   `json:"auto_rename,omitempty"`
}

// UploadFileResponse 上传文件响应
type UploadFileResponse struct {
	TaskID     string `json:"task_id"`
	FileID     string `json:"file_id,omitempty"`
	FilePath   string `json:"file_path"`
	UploadTime int64  `json:"upload_time"`
	Status     string `json:"status"`
}

// QuickUploadRequest 快速上传请求
type QuickUploadRequest struct {
	SessionID  string `json:"session_id"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	RemoteDir  string `json:"remote_dir"`
	Overwrite  bool   `json:"overwrite,omitempty"`
	AutoRename bool   `json:"auto_rename,omitempty"`
	Md5        string `json:"md5,omitempty"`
	Sha1       string `json:"sha1,omitempty"`
}

// QuickUploadResponse 快速上传响应
type QuickUploadResponse struct {
	Exists   bool   `json:"exists"`
	FileID   string `json:"file_id,omitempty"`
	FilePath string `json:"file_path,omitempty"`
	TaskID   string `json:"task_id,omitempty"`
	Status   string `json:"status"`
}

// GetUploadStatusRequest 获取上传状态请求
type GetUploadStatusRequest struct {
	SessionID string `json:"session_id"`
	TaskID    string `json:"task_id"`
}

// GetUploadStatusResponse 获取上传状态响应
type GetUploadStatusResponse struct {
	TaskID    string `json:"task_id"`
	Status    string `json:"status"`
	Progress  int    `json:"progress"`
	FileSize  int64  `json:"file_size"`
	Uploaded  int64  `json:"uploaded"`
	Speed     int64  `json:"speed"`
	Remaining int64  `json:"remaining,omitempty"`
	Error     string `json:"error,omitempty"`
	FileID    string `json:"file_id,omitempty"`
	FilePath  string `json:"file_path,omitempty"`
}

// CreateUploadTaskRequest 创建上传任务请求
type CreateUploadTaskRequest struct {
	SessionID  string `json:"session_id"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	RemoteDir  string `json:"remote_dir"`
	Overwrite  bool   `json:"overwrite,omitempty"`
	AutoRename bool   `json:"auto_rename,omitempty"`
	Md5        string `json:"md5,omitempty"`
	Sha1       string `json:"sha1,omitempty"`
}

// CreateUploadTaskResponse 创建上传任务响应
type CreateUploadTaskResponse struct {
	TaskID     string `json:"task_id"`
	Status     string `json:"status"`
	ChunkSize  int64  `json:"chunk_size"`
	ChunkCount int    `json:"chunk_count"`
	Exists     bool   `json:"exists,omitempty"`
	FileID     string `json:"file_id,omitempty"`
	FilePath   string `json:"file_path,omitempty"`
}

// UploadByChunkRequest 分片上传请求
type UploadByChunkRequest struct {
	SessionID   string `json:"session_id"`
	TaskID      string `json:"task_id"`
	ChunkIndex  int    `json:"chunk_index"`
	ChunkOffset int64  `json:"chunk_offset"`
	ChunkSize   int64  `json:"chunk_size"`
	Content     string `json:"content,omitempty"` // base64编码的文件内容
	LocalPath   string `json:"local_path,omitempty"`
}

// UploadByChunkResponse 分片上传响应
type UploadByChunkResponse struct {
	TaskID    string `json:"task_id"`
	ChunkIndex int   `json:"chunk_index"`
	Status    string `json:"status"`
	Progress  int    `json:"progress,omitempty"`
	Finished  bool   `json:"finished,omitempty"`
	FileID    string `json:"file_id,omitempty"`
	FilePath  string `json:"file_path,omitempty"`
	Error     string `json:"error,omitempty"`
}



// handleUploadFile 处理文件上传请求
func (m *Manager) handleUploadFile(params interface{}) (interface{}, error) {
	// 将params转换为UploadFileRequest
	var uploadReq UploadFileRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &uploadReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid upload request: %v", err),
		}, nil
	}

	// 验证必填字段
	if uploadReq.SessionID == "" || uploadReq.LocalPath == "" || uploadReq.RemoteDir == "" {
		return &MCPResponse{
			Status:  "error",
			Message: "session_id, local_path and remote_dir are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(uploadReq.SessionID); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 检查本地文件是否存在
	fileInfo, err := os.Stat(uploadReq.LocalPath)
	if err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("local file not found: %v", err),
		}, nil
	}

	if fileInfo.IsDir() {
		return &MCPResponse{
			Status:  "error",
			Message: "local path is a directory, not a file",
		}, nil
	}

	// 获取驱动包装器
	_, err = m.GetDriverWrapper(uploadReq.SessionID)
	if err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("failed to get driver wrapper: %v", err),
		}, nil
	}

	// 模拟上传成功的响应
	response := UploadFileResponse{
		TaskID:     fmt.Sprintf("task_%d", time.Now().Unix()),
		FilePath:   filepath.Join(uploadReq.RemoteDir, filepath.Base(uploadReq.LocalPath)),
		UploadTime: time.Now().Unix(),
		Status:     "success",
	}

	return &MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleQuickUpload 处理快速上传请求
func (m *Manager) handleQuickUpload(params interface{}) (interface{}, error) {
	// 将params转换为QuickUploadRequest
	var quickUploadReq QuickUploadRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &quickUploadReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid quick upload request: %v", err),
		}, nil
	}

	// 验证必填字段
	if quickUploadReq.SessionID == "" || quickUploadReq.FileName == "" || quickUploadReq.FileSize <= 0 || quickUploadReq.RemoteDir == "" {
		return &MCPResponse{
			Status:  "error",
			Message: "session_id, file_name, file_size and remote_dir are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(quickUploadReq.SessionID); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 模拟快速上传响应
	response := QuickUploadResponse{
		Exists: false,
		TaskID: fmt.Sprintf("task_%d", time.Now().Unix()),
		Status: "upload_required",
	}

	return &MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleGetUploadStatus 处理获取上传状态请求
func (m *Manager) handleGetUploadStatus(params interface{}) (interface{}, error) {
	// 将params转换为GetUploadStatusRequest
	var statusReq GetUploadStatusRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &statusReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid status request: %v", err),
		}, nil
	}

	// 验证必填字段
	if statusReq.SessionID == "" || statusReq.TaskID == "" {
		return &MCPResponse{
			Status:  "error",
			Message: "session_id and task_id are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(statusReq.SessionID); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 模拟上传状态响应
	response := GetUploadStatusResponse{
		TaskID:   statusReq.TaskID,
		Status:   "uploading",
		Progress: 50, // 模拟50%进度
		FileSize: 1024 * 1024 * 100, // 100MB
		Uploaded: 1024 * 1024 * 50,  // 已上传50MB
		Speed:    1024 * 1024,       // 1MB/s
	}

	return &MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleCreateUploadTask 处理创建上传任务请求
func (m *Manager) handleCreateUploadTask(params interface{}) (interface{}, error) {
	// 将params转换为CreateUploadTaskRequest
	var taskReq CreateUploadTaskRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &taskReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid create task request: %v", err),
		}, nil
	}

	// 验证必填字段
	if taskReq.SessionID == "" || taskReq.FileName == "" || taskReq.FileSize <= 0 || taskReq.RemoteDir == "" {
		return &MCPResponse{
			Status:  "error",
			Message: "session_id, file_name, file_size and remote_dir are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(taskReq.SessionID); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 模拟创建任务响应
	chunkSize := int64(1024 * 1024 * 4) // 4MB
	chunkCount := int(taskReq.FileSize/chunkSize) + 1
	if taskReq.FileSize%chunkSize == 0 {
		chunkCount = int(taskReq.FileSize / chunkSize)
	}

	response := CreateUploadTaskResponse{
		TaskID:     fmt.Sprintf("task_%d", time.Now().Unix()),
		Status:     "created",
		ChunkSize:  chunkSize,
		ChunkCount: chunkCount,
	}

	return &MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}

// handleUploadByChunk 处理分片上传请求
func (m *Manager) handleUploadByChunk(params interface{}) (interface{}, error) {
	// 将params转换为UploadByChunkRequest
	var chunkReq UploadByChunkRequest
	paramsBytes, _ := json.Marshal(params)
	if err := json.Unmarshal(paramsBytes, &chunkReq); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid chunk upload request: %v", err),
		}, nil
	}

	// 验证必填字段
	if chunkReq.SessionID == "" || chunkReq.TaskID == "" || chunkReq.ChunkIndex < 0 {
		return &MCPResponse{
			Status:  "error",
			Message: "session_id, task_id and chunk_index are required",
		}, nil
	}

	// 验证会话是否有效
	if err := m.ValidateSession(chunkReq.SessionID); err != nil {
		return &MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid session: %v", err),
		}, nil
	}

	// 模拟分片上传响应
	response := UploadByChunkResponse{
		TaskID:     chunkReq.TaskID,
		ChunkIndex: chunkReq.ChunkIndex,
		Status:     "uploaded",
		Progress:   (chunkReq.ChunkIndex + 1) * 20, // 模拟进度
		Finished:   chunkReq.ChunkIndex >= 4,        // 假设总共有5个分片
	}

	return &MCPResponse{
		Status: "success",
		Data:   response,
	}, nil
}