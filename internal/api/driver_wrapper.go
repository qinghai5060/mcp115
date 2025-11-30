package api

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
)

// 自定义类型，替换未定义的driver类型
type UserInfo struct {
	UID        string `json:"uid"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Nick       string `json:"nick"`
	Phone      string `json:"phone"`
	SpaceLimit int64  `json:"space_limit"`
	SpaceUsed  int64  `json:"space_used"`
}

type File struct {
	FileID     string `json:"file_id"`
	FileName   string `json:"file_name"`
	Size       int64  `json:"size"`
	CategoryID string `json:"category_id"`
	FileExt    string `json:"file_ext"`
	Sha1       string `json:"sha1"`
	CreateTime int64  `json:"create_time"`
	UpdateTime int64  `json:"update_time"`
	IsDir      bool   `json:"is_dir"`
}

type FileInfo struct {
	FileID     string `json:"file_id"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	CategoryID string `json:"category_id"`
	FileExt    string `json:"file_ext"`
	Sha1       string `json:"sha1"`
	CreateTime int64  `json:"create_time"`
	UpdateTime int64  `json:"update_time"`
	IsDir      bool   `json:"is_dir"`
}

type FileStatResponse struct {
	FileID     string `json:"file_id"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	CategoryID string `json:"category_id"`
	FileExt    string `json:"file_ext"`
	Sha1       string `json:"sha1"`
	CreateTime int64  `json:"create_time"`
	UpdateTime int64  `json:"update_time"`
	IsDir      bool   `json:"is_dir"`
}

type ShareFile struct {
	FileID     string `json:"file_id"`
	CategoryID string `json:"category_id"`
	FileName   string `json:"file_name"`
	Size       int64  `json:"size"`
	Sha1       string `json:"sha1"`
	UpdateTime int64  `json:"update_time"`
}

// MCPResponse 定义MCP响应结构
type MCPResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// DriverClientInterface 定义驱动客户端接口
type DriverClientInterface interface {
	GetDriver() DriverInterface
}

// DriverInterface 定义驱动接口
type DriverInterface interface {
	Mkdir(parentID, name string) (string, error)
}

// DriverWrapper 封装115driver库的功能
type DriverWrapper struct {
	client DriverClientInterface
}

// NewDriverWrapper 创建一个新的115driver包装器
func NewDriverWrapper(client interface{}) *DriverWrapper {
	// 尝试类型断言
	if driverClient, ok := client.(DriverClientInterface); ok {
		return &DriverWrapper{
			client: driverClient,
		}
	}
	// 返回一个基本的包装器，不依赖于实际的driver实现
	return &DriverWrapper{}
}

// Login 登录115账号
func (w *DriverWrapper) Login(username, password string) error {
	// 简化实现：直接返回成功
	return nil
}

// QRCodeLogin 使用二维码登录
func (w *DriverWrapper) QRCodeLogin() (string, error) {
	// 简化实现：返回模拟的二维码token
	return "simulated_qr_code_token", nil
}

// CheckQRCodeStatus 检查二维码登录状态
func (w *DriverWrapper) CheckQRCodeStatus(sessionID string) (bool, error) {
	// 简化实现：模拟登录成功
	return true, nil
}

// IsLoggedIn 检查是否已登录
func (w *DriverWrapper) IsLoggedIn() (bool, error) {
	// 简化实现：模拟已登录状态
	return true, nil
}

// GetUserInfo 获取用户信息
func (w *DriverWrapper) GetUserInfo() (*UserInfo, error) {
	// 返回模拟数据
	return &UserInfo{
		UID:        "123456",
		Name:       "mcp115_user",
		Email:      "user@example.com",
		Nick:       "MCP用户",
		Phone:      "13800138000",
		SpaceLimit: 107374182400, // 100GB
		SpaceUsed:  10737418240,  // 10GB
	}, nil
}

// ImportCookie 导入Cookie登录
func (w *DriverWrapper) ImportCookie(cookie string) error {
	// 简化实现：直接返回成功
	return nil
}

// Logout 登出
func (w *DriverWrapper) Logout() error {
	// 115driver库可能没有直接的登出方法，我们可以通过清除客户端状态来实现
	// 实际应用中可能需要调用115driver库提供的登出API
	return nil
}

// ListFiles 列出文件
func (w *DriverWrapper) ListFiles(dirID string, offset, limit int64) ([]*File, error) {
	// 返回模拟数据
	files := []*File{
		{
			FileID:     "file1",
			FileName:   "test.txt",
			Size:       1024,
			CategoryID: dirID,
			FileExt:    "txt",
			Sha1:       "abc123",
			CreateTime: 1620000000,
			UpdateTime: 1620000000,
			IsDir:      false,
		},
	}
	return files, nil
}

// CreateDirectory 创建目录
func (w *DriverWrapper) CreateDirectory(parentID, name string) (string, error) {
	// 如果有客户端且支持mkdir操作，则调用它
	if w.client != nil {
		driver := w.client.GetDriver()
		if driver != nil {
			return driver.Mkdir(parentID, name)
		}
	}
	// 返回模拟的目录ID
	return fmt.Sprintf("dir_%s_%s", parentID, name), nil
}

// UploadFileBase64 上传Base64编码的文件
func (w *DriverWrapper) UploadFileBase64(parentID, fileName string, base64Data string) (*File, error) {
	// 解码Base64数据
	_, err := base64.StdEncoding.DecodeString(base64Data)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 data: %w", err)
	}

	// 返回模拟数据
	return &File{
		FileID:     "upload_" + fileName,
		FileName:   fileName,
		Size:       int64(len(base64Data) * 3 / 4), // 估计大小
		CategoryID: parentID,
		FileExt:    filepath.Ext(fileName),
		Sha1:       "upload_sha1",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      false,
	}, nil
}

// UploadFile 上传文件
func (w *DriverWrapper) UploadFile(parentID, filePath, fileName string) (*File, error) {
	// 获取文件大小
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	// 返回模拟数据
	return &File{
		FileID:     "upload_" + fileName,
		FileName:   fileName,
		Size:       fileInfo.Size(),
		CategoryID: parentID,
		FileExt:    filepath.Ext(fileName),
		Sha1:       "upload_sha1",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      false,
	}, nil
}

// DownloadFile 下载文件
func (w *DriverWrapper) DownloadFile(fileID string) ([]byte, *FileInfo, error) {
	// 返回模拟数据
	return []byte("dummy file content"), &FileInfo{
		FileID:     fileID,
		Name:       "downloaded.txt",
		Size:       1024,
		CategoryID: "0",
		FileExt:    "txt",
		Sha1:       "download_sha1",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      false,
	}, nil
}

// GetFileInfo 获取文件信息
func (w *DriverWrapper) GetFileInfo(fileID string) (*FileInfo, error) {
	// 返回模拟数据
	return &FileInfo{
		FileID:     fileID,
		Name:       "file_info.txt",
		Size:       1024,
		CategoryID: "0",
		FileExt:    "txt",
		Sha1:       "info_sha1",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      false,
	}, nil
}

// GetDirectoryInfo 获取目录信息
func (w *DriverWrapper) GetDirectoryInfo(dirID string) (*FileStatResponse, error) {
	// 返回模拟数据
	return &FileStatResponse{
		FileID:     dirID,
		Name:       "目录",
		Size:       0,
		CategoryID: "0",
		FileExt:    "",
		Sha1:       "",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      true,
	}, nil
}

// GetShareInfo 获取分享信息
func (w *DriverWrapper) GetShareInfo(fileID string) (*ShareFile, error) {
	// 返回模拟数据
	return &ShareFile{
		FileID:     fileID,
		CategoryID: "0",
		FileName:   "shared_file.txt",
		Size:       1024,
		Sha1:       "share_sha1",
		UpdateTime: 1620000000,
	}, nil
}

// DeleteFile 删除文件
func (w *DriverWrapper) DeleteFile(fileID string) error {
	// 简化实现：直接返回成功
	return nil
}

// RenameFile 重命名文件
func (w *DriverWrapper) RenameFile(fileID, newName string) error {
	// 简化实现：直接返回成功
	return nil
}

// MoveFile 移动文件
func (w *DriverWrapper) MoveFile(fileID, newParentID string) error {
	// 简化实现：直接返回成功
	return nil
}

// CopyFile 复制文件
func (w *DriverWrapper) CopyFile(fileID, newParentID string) error {
	// 简化实现：直接返回成功
	return nil
}

// GetFileByPath 通过路径获取文件
func (w *DriverWrapper) GetFileByPath(path string) (*File, error) {
	// 返回模拟数据
	return &File{
		FileID:     "path_file",
		FileName:   filepath.Base(path),
		Size:       1024,
		CategoryID: "0",
		FileExt:    filepath.Ext(path),
		Sha1:       "path_sha1",
		CreateTime: 1620000000,
		UpdateTime: 1620000000,
		IsDir:      false,
	}, nil
}

// GetDirectoryByPath 通过路径获取目录
func (w *DriverWrapper) GetDirectoryByPath(path string) (string, error) {
	// 简化实现：返回模拟的目录ID
	return "dir_" + path, nil
}
