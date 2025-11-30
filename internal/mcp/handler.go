package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/mcp115/internal/api"
	"github.com/mcp115/internal/common"
	"github.com/mcp115/internal/config"
	"github.com/mcp115/internal/driver"
)

// Server 表示MCP服务器
type Server struct {
	config     *config.Config
	driverMgr  *driver.Manager
	apiMgr     *api.Manager
	handlers   map[string]common.HandlerFunc
	middleware []common.Middleware
}

// NewServer 创建一个新的MCP服务器实例
func NewServer(cfg *config.Config) (*Server, error) {
	driverMgr, err := driver.NewManager(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create driver manager: %w", err)
	}

	// 创建会话管理器
	sessionMgr, err := driver.NewSessionManager(cfg.Session.StoragePath, cfg.Session.Timeout)
	if err != nil {
		return nil, fmt.Errorf("failed to create session manager: %w", err)
	}

	// 创建API管理器
	apiMgr := api.NewManager(cfg, driverMgr, sessionMgr)

	server := &Server{
		config:    cfg,
		driverMgr: driverMgr,
		apiMgr:    apiMgr,
		handlers:  make(map[string]common.HandlerFunc),
	}

	// 注册默认中间件
	server.Use(LoggingMiddleware)

	// 注册API处理器
	apiMgr.RegisterHandlers(server)

	return server, nil
}

// RegisterHandler 注册MCP处理器
func (s *Server) RegisterHandler(action string, handler common.HandlerFunc) {
	// 应用所有中间件
	handledFunc := handler
	for i := len(s.middleware) - 1; i >= 0; i-- {
		handledFunc = s.middleware[i](handledFunc)
	}

	s.handlers[action] = handledFunc
}

// Use 添加中间件
func (s *Server) Use(middleware ...common.Middleware) {
	s.middleware = append(s.middleware, middleware...)
}

// Start 启动MCP服务器
func (s *Server) Start() error {
	http.HandleFunc("/mcp", s.handleRequest)

	addr := fmt.Sprintf("%s:%d", s.config.Server.Host, s.config.Server.Port)
	log.Printf("MCP server starting on %s", addr)

	return http.ListenAndServe(addr, nil)
}

// handleRequest 处理HTTP请求
func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var payload common.MCPPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		response := &common.MCPResponse{
			Status:  "error",
			Message: "Invalid payload format",
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// 查找处理器
	handler, exists := s.handlers[payload.Action]
	if !exists {
		w.WriteHeader(http.StatusNotFound)
		response := &common.MCPResponse{
			Status:  "error",
			Message: fmt.Sprintf("Action '%s' not found", payload.Action),
		}
		json.NewEncoder(w).Encode(response)
		return
	}

	// 执行处理器
	response, err := handler(payload.Params)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		response = &common.MCPResponse{
			Status:  "error",
			Message: err.Error(),
		}
	}

	// 设置响应头并返回
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// LoggingMiddleware 记录请求日志的中间件
func LoggingMiddleware(next common.HandlerFunc) common.HandlerFunc {
	return func(params interface{}) (*common.MCPResponse, error) {
		log.Printf("Processing request with params: %+v", params)
		response, err := next(params)
		if err != nil {
			log.Printf("Request failed: %v", err)
		} else {
			log.Printf("Request succeeded, response status: %s", response.Status)
		}
		return response, err
	}
}
