# MCP-115Driver 配置文档

本文档详细说明了 MCP-115Driver 插件的配置选项、环境变量、配置文件设置以及各种参数的说明和用法。

## 目录

1. [配置概述](#配置概述)
2. [环境变量](#环境变量)
3. [配置文件](#配置文件)
4. [命令行参数](#命令行参数)
5. [调试模式](#调试模式)
6. [高级配置](#高级配置)
7. [安全配置](#安全配置)
8. [性能配置](#性能配置)

## 配置概述

MCP-115Driver 提供了多种配置方式，优先级从高到低依次为：

1. **命令行参数**：直接在启动命令中指定的参数，具有最高优先级
2. **环境变量**：通过操作系统环境变量设置的配置项
3. **配置文件**：通过配置文件指定的设置
4. **默认值**：系统内置的默认配置

## 环境变量

以下是所有可用的环境变量配置选项：

### 基础配置

| 环境变量 | 类型 | 默认值 | 描述 |
|---------|------|--------|------|
| `MCP_PORT` | 整数 | 8080 | 服务监听端口 |
| `MCP_HOST` | 字符串 | 0.0.0.0 | 服务监听地址 |
| `MCP_LOG_LEVEL` | 字符串 | info | 日志级别：debug, info, warn, error |
| `MCP_LOG_FORMAT` | 字符串 | text | 日志格式：text, json |
| `MCP_DEBUG_MODE` | 布尔值 | false | 是否启用调试模式 |

### 认证配置

| 环境变量 | 类型 | 默认值 | 描述 |
|---------|------|--------|------|
| `MCP_SESSION_TIMEOUT` | 整数 | 3600 | 会话超时时间（秒） |
| `MCP_SESSION_CLEANUP_INTERVAL` | 整数 | 600 | 会话清理间隔（秒） |
| `MCP_MAX_SESSIONS` | 整数 | 1000 | 最大并发会话数 |

### 存储配置

| 环境变量 | 类型 | 默认值 | 描述 |
|---------|------|--------|------|
| `MCP_TEMP_DIR` | 字符串 | /tmp | 临时文件存储目录 |
| `MCP_MAX_TEMP_FILE_SIZE` | 整数 | 1073741824 | 最大临时文件大小（字节，默认1GB） |
| `MCP_TEMP_FILE_CLEANUP_INTERVAL` | 整数 | 3600 | 临时文件清理间隔（秒） |

### 网络配置

| 环境变量 | 类型 | 默认值 | 描述 |
|---------|------|--------|------|
| `MCP_HTTP_TIMEOUT` | 整数 | 300 | HTTP请求超时时间（秒） |
| `MCP_HTTP_RETRY_COUNT` | 整数 | 3 | HTTP请求重试次数 |
| `MCP_HTTP_RETRY_DELAY` | 整数 | 1 | HTTP请求重试延迟（秒） |
| `MCP_MAX_UPLOAD_SIZE` | 整数 | 10737418240 | 最大上传文件大小（字节，默认10GB） |
| `MCP_CHUNK_SIZE` | 整数 | 10485760 | 分块上传/下载的块大小（字节，默认10MB） |

### 115网盘特有配置

| 环境变量 | 类型 | 默认值 | 描述 |
|---------|------|--------|------|
| `MCP_115_API_HOST` | 字符串 | https://upland-api.115.com | 115网盘API主机地址 |
| `MCP_115_APP_KEY` | 字符串 | 空 | 115网盘应用密钥（可选） |
| `MCP_115_MAX_CONNECTIONS` | 整数 | 10 | 与115网盘服务器的最大连接数 |

## 配置文件

MCP-115Driver 支持通过 JSON 或 YAML 格式的配置文件进行配置。默认情况下，程序会按以下顺序查找配置文件：

1. 当前工作目录下的 `.mcp_config.json` 或 `.mcp_config.yaml`
2. 用户主目录下的 `.mcp/mcp_config.json` 或 `.mcp/mcp_config.yaml`
3. `/etc/mcp/mcp_config.json` 或 `/etc/mcp/mcp_config.yaml`

### JSON 配置文件示例

```json
{
  "port": 8080,
  "host": "0.0.0.0",
  "log_level": "info",
  "debug_mode": false,
  "session": {
    "timeout": 3600,
    "cleanup_interval": 600,
    "max_sessions": 1000
  },
  "storage": {
    "temp_dir": "/tmp/mcp_temp",
    "max_temp_file_size": 1073741824,
    "temp_file_cleanup_interval": 3600
  },
  "network": {
    "http_timeout": 300,
    "http_retry_count": 3,
    "http_retry_delay": 1,
    "max_upload_size": 10737418240,
    "chunk_size": 10485760
  },
  "115": {
    "api_host": "https://upland-api.115.com",
    "max_connections": 10
  }
}
```

### YAML 配置文件示例

```yaml
port: 8080
host: "0.0.0.0"
log_level: "info"
debug_mode: false

session:
  timeout: 3600
  cleanup_interval: 600
  max_sessions: 1000

storage:
  temp_dir: "/tmp/mcp_temp"
  max_temp_file_size: 1073741824
  temp_file_cleanup_interval: 3600

network:
  http_timeout: 300
  http_retry_count: 3
  http_retry_delay: 1
  max_upload_size: 10737418240
  chunk_size: 10485760

115:
  api_host: "https://upland-api.115.com"
  max_connections: 10
```

## 命令行参数

MCP-115Driver 支持通过命令行参数配置，参数具有最高优先级，可以覆盖环境变量和配置文件中的设置。

### 基础参数

| 参数 | 类型 | 默认值 | 描述 |
|-----|------|--------|------|
| `--port`, `-p` | 整数 | 8080 | 服务监听端口 |
| `--host`, `-h` | 字符串 | 0.0.0.0 | 服务监听地址 |
| `--config`, `-c` | 字符串 | 无 | 指定配置文件路径 |
| `--log-level` | 字符串 | info | 日志级别：debug, info, warn, error |
| `--debug` | 布尔值 | false | 启用调试模式 |

### 高级参数

| 参数 | 类型 | 默认值 | 描述 |
|-----|------|--------|------|
| `--session-timeout` | 整数 | 3600 | 会话超时时间（秒） |
| `--temp-dir` | 字符串 | /tmp | 临时文件存储目录 |
| `--max-upload-size` | 整数 | 10737418240 | 最大上传文件大小（字节） |
| `--chunk-size` | 整数 | 10485760 | 分块上传/下载的块大小（字节） |
| `--http-timeout` | 整数 | 300 | HTTP请求超时时间（秒） |

### 启动示例

```bash
# 使用默认配置启动
./mcp115

# 指定端口启动
./mcp115 --port 9000

# 指定配置文件启动
./mcp115 --config /path/to/custom_config.json

# 启用调试模式
./mcp115 --debug --log-level debug

# 组合多个参数
./mcp115 --port 9000 --temp-dir /data/temp --max-upload-size 21474836480
```

## 调试模式

启用调试模式后，MCP-115Driver 将提供更详细的日志信息，包括请求/响应内容、内部状态和性能指标。调试模式可以通过以下方式启用：

1. 环境变量：`MCP_DEBUG_MODE=true`
2. 配置文件：`"debug_mode": true`
3. 命令行参数：`--debug`

### 调试模式特点

- 日志级别自动设置为 `debug`
- 记录所有 HTTP 请求和响应的详细信息
- 记录会话管理、文件操作等关键操作的详细过程
- 记录性能指标，如请求处理时间、文件传输速度等
- 在启动时显示完整的配置信息

### 调试日志示例

```
[DEBUG] 2023-11-01T10:15:23Z: 初始化配置: 端口=8080, 主机=0.0.0.0, 调试模式=true
[DEBUG] 2023-11-01T10:15:23Z: 加载配置文件: /path/to/config.json
[DEBUG] 2023-11-01T10:15:24Z: 服务启动成功，监听 0.0.0.0:8080
[DEBUG] 2023-11-01T10:16:30Z: 收到请求: command=login, parameters={username=user123}
[DEBUG] 2023-11-01T10:16:30Z: 处理登录请求，用户名: user123
[DEBUG] 2023-11-01T10:16:31Z: 115登录成功，用户ID: 12345678
[DEBUG] 2023-11-01T10:16:31Z: 创建会话，ID: ses_abc123xyz789, 超时: 3600秒
[DEBUG] 2023-11-01T10:16:31Z: 响应请求: status=success, time=1250ms
```

## 高级配置

### 会话管理配置

会话管理配置控制用户会话的创建、维护和过期处理：

| 配置项 | 描述 | 建议值 |
|-------|------|--------|
| `session.timeout` | 会话过期时间（秒） | 根据安全性要求设置，一般为 3600-7200 |
| `session.cleanup_interval` | 会话清理间隔（秒） | 小于超时时间，一般为 600-1200 |
| `session.max_sessions` | 最大并发会话数 | 根据系统资源设置，一般为 1000-5000 |

### 临时文件管理

临时文件管理配置控制上传/下载过程中临时文件的存储和清理：

| 配置项 | 描述 | 建议值 |
|-------|------|--------|
| `storage.temp_dir` | 临时文件目录 | 有足够空间的磁盘分区 |
| `storage.max_temp_file_size` | 单个临时文件大小限制 | 根据磁盘空间设置，默认1GB |
| `storage.temp_file_cleanup_interval` | 临时文件清理间隔（秒） | 建议为 3600（1小时） |

### 网络优化配置

网络配置可以根据您的网络环境和需求进行优化：

| 配置项 | 描述 | 建议值 |
|-------|------|--------|
| `network.http_timeout` | HTTP请求超时（秒） | 大文件传输时建议增大，如 600-1200 |
| `network.http_retry_count` | HTTP请求重试次数 | 网络不稳定时建议增大，如 3-5 |
| `network.http_retry_delay` | HTTP重试延迟（秒） | 建议为 1-3 |
| `network.max_upload_size` | 最大上传文件大小 | 根据服务端限制和磁盘空间设置 |
| `network.chunk_size` | 分块大小 | 网络带宽大时可增大，如 20-50MB |

## 安全配置

### 安全最佳实践

1. **禁用调试模式**：生产环境中应禁用调试模式，避免泄露敏感信息
   ```bash
   # 错误配置
   ./mcp115 --debug
   
   # 正确配置
   ./mcp115 --log-level info
   ```

2. **合理设置会话超时**：不要设置过长的会话超时时间
   ```json
   {
     "session": {
       "timeout": 3600  # 1小时
     }
   }
   ```

3. **限制上传大小**：设置合理的上传大小限制，防止资源滥用
   ```bash
   ./mcp115 --max-upload-size 1073741824  # 限制为1GB
   ```

4. **使用HTTPS**：如果通过网络访问，建议配合反向代理使用HTTPS

5. **IP访问限制**：在生产环境中，可通过防火墙限制访问IP

### 防止常见安全问题

- **跨站请求伪造(CSRF)**：所有接口都要求携带会话ID，减轻CSRF风险
- **SQL注入**：本项目不直接操作数据库，但要确保会话管理安全
- **文件上传漏洞**：限制上传文件大小和类型，检查文件内容
- **信息泄露**：生产环境中使用 `info` 或更高级别的日志级别

## 性能配置

### 性能优化建议

1. **合理设置分块大小**：
   ```bash
   # 网络带宽充足时
   ./mcp115 --chunk-size 20971520  # 20MB
   ```

2. **调整最大连接数**：
   ```json
   {
     "115": {
       "max_connections": 20
     }
   }
   ```

3. **优化临时文件目录**：
   - 使用高性能存储设备
   - 确保有足够的磁盘空间
   - 考虑使用内存文件系统（如tmpfs）提升性能

4. **配置CPU亲和性**：在多核系统上，可以设置进程亲和性以获得更好性能

### 资源监控

在生产环境中，建议监控以下资源使用情况：

- CPU使用率
- 内存使用情况
- 磁盘I/O
- 网络流量
- 并发连接数
- 请求响应时间

## 配置示例

### 开发环境配置

```yaml
port: 8080
host: "127.0.0.1"
log_level: "debug"
debug_mode: true

session:
  timeout: 7200  # 开发环境可适当延长
  cleanup_interval: 600
  max_sessions: 100

network:
  http_timeout: 300
  http_retry_count: 3
  chunk_size: 10485760
```

### 生产环境配置

```yaml
port: 8080
host: "0.0.0.0"
log_level: "info"
debug_mode: false

session:
  timeout: 3600
  cleanup_interval: 600
  max_sessions: 1000

storage:
  temp_dir: "/data/mcp_temp"
  max_temp_file_size: 5368709120  # 5GB
  temp_file_cleanup_interval: 3600

network:
  http_timeout: 600
  http_retry_count: 5
  max_upload_size: 21474836480  # 20GB
  chunk_size: 20971520  # 20MB

115:
  max_connections: 20
```

## 常见配置问题排查

### 端口被占用

**症状**：启动时显示端口已被占用

**解决方案**：
- 使用不同的端口：`--port 9000`
- 检查并关闭占用端口的进程
- 在配置文件中修改端口设置

### 权限错误

**症状**：无法写入临时文件或访问配置文件

**解决方案**：
- 检查目录权限：`chmod 755 /path/to/temp_dir`
- 确保运行用户有适当权限
- 更改临时文件目录到有写权限的位置

### 性能问题

**症状**：上传/下载速度慢或请求响应时间长

**解决方案**：
- 增大分块大小
- 调整HTTP超时时间
- 检查网络连接和带宽
- 监控系统资源使用情况

### 内存使用过高

**症状**：内存占用过高或出现OOM错误

**解决方案**：
- 减小分块大小
- 限制最大并发会话数
- 增加临时文件清理频率
- 监控大文件上传/下载操作
