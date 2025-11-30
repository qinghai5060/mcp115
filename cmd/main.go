package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mcp115/internal/config"
	"github.com/mcp115/internal/mcp"
)

func main() {
	// 解析命令行参数
	configPath := flag.String("config", "/etc/mcp115/config.json", "Path to configuration file")
	port := flag.Int("port", 6115, "Server port (override config)")
	host := flag.String("host", "127.0.0.1", "Server host (override config)")
	debug := flag.Bool("debug", false, "Enable debug mode")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Printf("Warning: Failed to load configuration from %s: %v\n", *configPath, err)
		// 创建默认配置
		cfg = &config.Config{
			Server: config.ServerConfig{
				Host: "127.0.0.1",
				Port: 6115,
			},
			Driver: config.DriverConfig{
				Timeout:    30,
				RetryCount: 3,
				UserAgent:  "MCP115/1.0.0",
			},
			Session: config.SessionConfig{
				MaxSessions: 100,
				Timeout:     24 * time.Hour,
				StoragePath: "./sessions",
			},
			Security: config.SecurityConfig{
				EnableCORS:     true,
				AllowedOrigins: []string{"*"},
			},
		}
		log.Println("Using default configuration")
	}

	// 覆盖配置（如果提供了命令行参数）
	if *port > 0 {
		cfg.Server.Port = *port
	}
	if *host != "" {
		cfg.Server.Host = *host
	}
	// 移除对不存在的App.Debug字段的引用
	if *debug {
		log.Println("Debug mode enabled")
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// 创建MCP服务器
	server, err := mcp.NewServer(cfg)
	if err != nil {
		log.Fatalf("Failed to create MCP server: %v", err)
	}

	// 启动服务器（非阻塞）
	go func() {
		if err := server.Start(); err != nil {
			log.Fatalf("Failed to start MCP server: %v", err)
		}
	}()

	log.Printf("MCP server started successfully on %s:%d", cfg.Server.Host, cfg.Server.Port)

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down MCP server...")
	log.Println("MCP server exited")
}
