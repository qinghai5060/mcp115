package common

// MCPPayload 表示MCP协议的请求载荷
type MCPPayload struct {
	Action string      `json:"action"`
	Params interface{} `json:"params,omitempty"`
}

// MCPResponse 表示MCP协议的响应
type MCPResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// HandlerFunc 定义MCP处理器函数类型
type HandlerFunc func(params interface{}) (*MCPResponse, error)

// Middleware 定义中间件类型
type Middleware func(next HandlerFunc) HandlerFunc
