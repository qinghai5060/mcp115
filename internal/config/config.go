package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
)

// Config 表示应用程序的配置
type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Driver   DriverConfig   `mapstructure:"driver"`
	Session  SessionConfig  `mapstructure:"session"`
	Security SecurityConfig `mapstructure:"security"`
}

// ServerConfig 表示服务器配置
type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

// DriverConfig 表示115driver配置
type DriverConfig struct {
	Timeout    int    `mapstructure:"timeout"`
	RetryCount int    `mapstructure:"retry_count"`
	UserAgent  string `mapstructure:"user_agent"`
}

// SessionConfig 表示会话配置
type SessionConfig struct {
	MaxSessions int           `mapstructure:"max_sessions"`
	Timeout     time.Duration `mapstructure:"timeout"`
	StoragePath string        `mapstructure:"storage_path"`
}

// SecurityConfig 表示安全配置
type SecurityConfig struct {
	EnableCORS     bool     `mapstructure:"enable_cors"`
	AllowedOrigins []string `mapstructure:"allowed_origins"`
}

// Load 从配置文件加载配置
func Load(configPath string) (*Config, error) {
	// 设置默认值
	viper.SetDefault("server.host", "127.0.0.1")
	viper.SetDefault("server.port", 6115)
	viper.SetDefault("driver.timeout", 30)
	viper.SetDefault("driver.retry_count", 3)
	viper.SetDefault("driver.user_agent", "MCP115/1.0.0")
	viper.SetDefault("session.max_sessions", 100)
	viper.SetDefault("session.timeout", 24*time.Hour)
	viper.SetDefault("session.storage_path", "./sessions")
	viper.SetDefault("security.enable_cors", true)
	viper.SetDefault("security.allowed_origins", []string{"*"})

	// 设置配置文件路径
	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		// 尝试在默认位置查找配置文件
		viper.AddConfigPath("./")
		viper.AddConfigPath("~/.mcp115/")
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
	}

	// 读取环境变量
	viper.AutomaticEnv()
	viper.SetEnvPrefix("MCP115")

	// 尝试读取配置文件
	err := viper.ReadInConfig()
	if err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// 配置文件不存在，使用默认值
			log.Println("No config file found, using default values")
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	} else {
		log.Printf("Using config file: %s", viper.ConfigFileUsed())
	}

	// 解析配置
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unable to decode config into struct: %w", err)
	}

	// 确保会话存储目录存在
	if err := os.MkdirAll(filepath.Dir(cfg.Session.StoragePath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create session storage directory: %w", err)
	}

	return &cfg, nil
}

// Save 保存配置到文件
func (c *Config) Save(filePath string) error {
	viper.Set("server", c.Server)
	viper.Set("driver", c.Driver)
	viper.Set("session", c.Session)
	viper.Set("security", c.Security)

	viper.SetConfigFile(filePath)
	return viper.WriteConfig()
}

// Validate 验证配置的有效性
func (c *Config) Validate() error {
	// 验证服务器配置
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	// 验证驱动配置
	if c.Driver.Timeout <= 0 {
		return fmt.Errorf("invalid driver timeout: %d", c.Driver.Timeout)
	}
	if c.Driver.RetryCount < 0 {
		return fmt.Errorf("invalid retry count: %d", c.Driver.RetryCount)
	}

	// 验证会话配置
	if c.Session.MaxSessions <= 0 {
		return fmt.Errorf("invalid max sessions: %d", c.Session.MaxSessions)
	}
	if c.Session.Timeout <= 0 {
		return fmt.Errorf("invalid session timeout: %v", c.Session.Timeout)
	}

	return nil
}
