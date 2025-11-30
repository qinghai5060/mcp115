# MCP-115Driver API 文档

本文档详细描述了 MCP-115Driver 插件提供的所有 MCP 接口，包括接口名称、参数、返回值和使用示例。

## 通用响应格式

所有 MCP 接口的响应都遵循以下格式：

```json
{
  "success": true,      // 操作是否成功
  "error_message": "", // 错误信息，成功时为空字符串
  "data": { ... }      // 响应数据，根据具体接口不同而不同
}
```

## 1. 认证与会话管理

### 1.1 登录

**命令**：`login`

**参数**：
- `username`: 字符串，115 用户名
- `password`: 字符串，115 密码

**返回数据**：
```json
{
  "success": true,
  "session_id": "string", // 会话 ID
  "user_info": {
    "uid": "string",
    "username": "string",
    "nickname": "string",
    "avatar_url": "string",
    "email": "string",
    "is_vip": true,
    "vip_expire": 1633046400,
    "member_type": 1
  }
}
```

**使用示例**：
```json
{
  "command": "login",
  "parameters": {
    "username": "your_username",
    "password": "your_password"
  }
}
```

### 1.2 登出

**命令**：`logout`

**参数**：
- `session_id`: 字符串，会话 ID

**返回数据**：
```json
{
  "success": true
}
```

### 1.3 获取用户信息

**命令**：`get_user_info`

**参数**：
- `session_id`: 字符串，会话 ID

**返回数据**：
```json
{
  "success": true,
  "user_info": {
    "uid": "string",
    "username": "string",
    "nickname": "string",
    "avatar_url": "string",
    "email": "string",
    "is_vip": true,
    "vip_expire": 1633046400,
    "member_type": 1
  }
}
```

## 2. 文件上传

### 2.1 普通文件上传

**命令**：`upload_file`

**参数**：
- `session_id`: 字符串，会话 ID
- `parent_id`: 字符串，父目录 ID，根目录为空字符串
- `file_name`: 字符串，文件名
- `file_size`: 整数，文件大小（字节）
- `file_data`: 字符串，Base64 编码的文件数据
- `chunk_index`: 整数，分块索引（从 0 开始）
- `chunk_count`: 整数，分块总数
- `is_last_chunk`: 布尔值，是否为最后一块

**返回数据**：
```json
{
  "success": true,
  "file_id": "string", // 只有最后一块上传完成后才会返回
  "chunk_index": 0,    // 当前上传的块索引
  "total_chunks": 1    // 总块数
}
```

### 2.2 快速上传（秒传）

**命令**：`quick_upload`

**参数**：
- `session_id`: 字符串，会话 ID
- `parent_id`: 字符串，父目录 ID，根目录为空字符串
- `file_name`: 字符串，文件名
- `file_size`: 整数，文件大小（字节）
- `file_md5`: 字符串，文件 MD5 值

**返回数据**：
```json
{
  "success": true,
  "file_id": "string"
}
```

## 3. 文件下载

### 3.1 获取下载链接

**命令**：`get_download_link`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_id`: 字符串，文件 ID

**返回数据**：
```json
{
  "success": true,
  "download_url": "string",
  "file_name": "string",
  "file_size": 1024
}
```

### 3.2 下载分享文件

**命令**：`download_shared_file`

**参数**：
- `share_code`: 字符串，分享提取码
- `password`: 字符串，分享密码（可选）
- `file_id`: 字符串，文件 ID（可选，不传则下载整个分享）

**返回数据**：
```json
{
  "success": true,
  "download_url": "string",
  "file_name": "string",
  "file_size": 1024
}
```

## 4. 文件列表和查询

### 4.1 列出目录内容

**命令**：`list_files`

**参数**：
- `session_id`: 字符串，会话 ID
- `parent_id`: 字符串，父目录 ID，根目录为空字符串
- `page`: 整数，页码（从 1 开始）
- `page_size`: 整数，每页数量
- `sort_by`: 字符串，排序字段（name, size, modify_time, create_time）
- `sort_order`: 字符串，排序顺序（asc, desc）

**返回数据**：
```json
{
  "success": true,
  "files": [
    {
      "file_id": "string",
      "file_name": "string",
      "file_size": 1024,
      "is_directory": false,
      "parent_id": "string",
      "modify_time": 1633046400,
      "create_time": 1633046400,
      "file_md5": "string",
      "file_type": "string"
    }
  ],
  "total_count": 100,
  "page": 1,
  "page_size": 50
}
```

### 4.2 搜索文件

**命令**：`search_files`

**参数**：
- `session_id`: 字符串，会话 ID
- `keyword`: 字符串，搜索关键词
- `parent_id`: 字符串，父目录 ID（可选，限制搜索范围）
- `file_type`: 字符串，文件类型过滤（可选）
- `page`: 整数，页码
- `page_size`: 整数，每页数量

**返回数据**：
```json
{
  "success": true,
  "files": [ ... ],
  "total_count": 100,
  "page": 1,
  "page_size": 50
}
```

### 4.3 获取文件详情

**命令**：`get_file_info`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_id`: 字符串，文件 ID

**返回数据**：
```json
{
  "success": true,
  "file_info": {
    "file_id": "string",
    "file_name": "string",
    "file_size": 1024,
    "is_directory": false,
    "parent_id": "string",
    "modify_time": 1633046400,
    "create_time": 1633046400,
    "file_md5": "string",
    "file_type": "string",
    "download_count": 5,
    "share_count": 2
  }
}
```

## 5. 文件操作

### 5.1 创建目录

**命令**：`create_directory`

**参数**：
- `session_id`: 字符串，会话 ID
- `parent_id`: 字符串，父目录 ID
- `dir_name`: 字符串，目录名称

**返回数据**：
```json
{
  "success": true,
  "dir_id": "string",
  "dir_name": "string"
}
```

### 5.2 删除文件/目录

**命令**：`delete_files`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_ids`: 字符串数组，文件/目录 ID 列表
- `recursive`: 布尔值，删除目录时是否递归删除子内容

**返回数据**：
```json
{
  "success": true,
  "deleted_ids": ["string"],
  "failed_ids": ["string"]
}
```

### 5.3 重命名文件/目录

**命令**：`rename_file`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_id`: 字符串，文件/目录 ID
- `new_name`: 字符串，新名称

**返回数据**：
```json
{
  "success": true
}
```

### 5.4 移动文件/目录

**命令**：`move_files`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_ids`: 字符串数组，文件/目录 ID 列表
- `target_id`: 字符串，目标目录 ID
- `overwrite`: 布尔值，是否覆盖同名文件

**返回数据**：
```json
{
  "success": true,
  "moved_ids": ["string"],
  "failed_ids": ["string"]
}
```

### 5.5 复制文件/目录

**命令**：`copy_files`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_ids`: 字符串数组，文件/目录 ID 列表
- `target_id`: 字符串，目标目录 ID
- `overwrite`: 布尔值，是否覆盖同名文件

**返回数据**：
```json
{
  "success": true,
  "copied_ids": ["string"],
  "failed_ids": ["string"]
}
```

## 6. 文件分享

### 6.1 创建分享

**命令**：`create_share`

**参数**：
- `session_id`: 字符串，会话 ID
- `file_ids`: 字符串数组，文件/目录 ID 列表
- `password`: 字符串，分享密码（可选）
- `expire_time`: 整数，过期时间（小时，0表示永久）
- `download_count`: 整数，下载次数限制（0表示不限制）
- `description`: 字符串，分享描述（可选）

**返回数据**：
```json
{
  "success": true,
  "share_info": {
    "share_id": "string",
    "share_code": "string",
    "share_url": "string",
    "password": "string",
    "expire_time": 1633046400,
    "download_count": 0,
    "file_count": 1
  }
}
```

### 6.2 获取分享信息

**命令**：`get_share_info`

**参数**：
- `share_code`: 字符串，分享提取码
- `password`: 字符串，分享密码（如果有）

**返回数据**：
```json
{
  "success": true,
  "share_info": {
    "share_id": "string",
    "share_code": "string",
    "share_url": "string",
    "creator": "string",
    "create_time": 1633046400,
    "expire_time": 1633046400,
    "file_count": 1,
    "file_list": [ ... ]
  }
}
```

### 6.3 列出分享文件

**命令**：`list_shared_files`

**参数**：
- `share_code`: 字符串，分享提取码
- `password`: 字符串，分享密码（如果有）
- `parent_id`: 字符串，父目录 ID（可选）
- `page`: 整数，页码
- `page_size`: 整数，每页数量

**返回数据**：
```json
{
  "success": true,
  "files": [ ... ],
  "total_count": 100,
  "page": 1,
  "page_size": 50
}
```

## 7. 错误码说明

| 错误码 | 错误信息 | 说明 |
|--------|----------|------|
| 400 | invalid request parameters | 请求参数错误 |
| 401 | session not found | 会话不存在 |
| 401 | session expired | 会话已过期 |
| 403 | permission denied | 权限不足 |
| 404 | file not found | 文件不存在 |
| 500 | internal server error | 服务器内部错误 |
| 502 | driver error | 115driver 错误 |

## 8. 使用示例

### 完整工作流程示例

1. **登录**：
```json
{
  "command": "login",
  "parameters": {
    "username": "user123",
    "password": "pass456"
  }
}
```

2. **列出根目录文件**：
```json
{
  "command": "list_files",
  "parameters": {
    "session_id": "session_123",
    "parent_id": "",
    "page": 1,
    "page_size": 50
  }
}
```

3. **上传文件**：
```json
{
  "command": "upload_file",
  "parameters": {
    "session_id": "session_123",
    "parent_id": "",
    "file_name": "document.pdf",
    "file_size": 102400,
    "file_data": "JVBERi0xLjMNCiXi48/TDQoNCjEgMCBvYmoNCjw8DQovVHlwZSAvQ2F0YWxvZw0KL091dGxpbmVzIDIgMCBSDQovUGFnZXMgMyAwIFINCj4+DQplbmRvYmoNCg0KMiAwIG9iag0KDQo8DQovVHlwZSAvUGFnZQ0KL0NvdW50IDANCj4+DQplbmRvYmoNCg0KMyAwIG9iag0KDQo8DQovVHlwZSAvQ2F0YWxvZw0KL091dGxpbmVzIDMgMCBSDQovUGFnZXMgNCAwIFINCj4+DQplbmRvYmoNCg0KKioqVGVzdCBNYWludGVyIFBkZgotLS0NCj4+DQplbmRvYmoNCg0KNCAwIG9iag0KDQpbL1BERiAvVGV4dF0NCmVuZG9iag0KDQo1IDAgb2JqDQoNCjw8DQovVHlwZSAvRm9udA0KL0YxIDkgMCBSDQovQmFzZUZvbnQgL0hlbHZldGljYQ0KL0VuY29kaW5nIC9XaW5BbnNpRW5jb2RpbmcNCj4+DQplbmRvYmoNCg0KNiAwIG9iag0KDQovRjEgMDAyNzIgVg0KDQo+Pg0KZW5kb2JqDQoNCjgKMjAuOCBUZg0KDQo8PA0KL1RlY2hUZXh0IDIgMCBSDQo+Pg0KZW5kb2JqDQoNCjEwIDAgb2JqDQoNCjw8DQovQ3JlYXRpb25EYXRlIChEOjIwMjJjOThiMDFhOTc4NmNlODU4MjhjMjZmY2VjZDVjZThkMmU0MTcpDQovTW9kRGF0ZSAoRC0yMDIyYzk4YjAxYTk3ODZjZTg1ODI4YzI2ZmNlY2Q1Y2U4ZDJlNDE3KQ0KPj4NCmVuZG9iag0KDQoxMSAwIG9iag0KDQo8PA0KL1R5cGUgL0ZvbnQNCi9GMSAxMCAwIFINCj4+DQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQoNCjEyIDAgb2JqDQoNCjwgL1R5cGUgL0NhdGFsb2cNCi9DcmVhdGlvbkRhdGUgKEQ6MjAyMmM5OGIwMWE5Nzg2Y2U4NTgyOGMyNmZjZWNkNWNlOGQyZTQxNykNCi9Nb2R1RnVuY3Rpb24gKEQ6MjAyMmM5OGIwMWE5Nzg2Y2U4NTgyOGMyNmZjZWNkNWNlOGQyZTQxNykNCi9Nb2REYXRlIChEOjIwMjJjOThiMDFhOTc4NmNlODU4MjhjMjZmY2VjZDVjZThkMmU0MTcpDQovVGV4dFggNiAwIFINCj4+DQplbmRvYmoNCg0KMTMgMCBvYmoNCg0KPDwgL1R5cGUgL1BhZ2UNCi9QYXJlbnQgMSAwIFINCj4+DQplbmRvYmoNCg0KMTQgMCBvYmoNCg0KPDwgL0xlbmd0aCAxMDE5OQ0KL0ZvbnQgL0lJR1QNCi9XaWR0aCAzMTAwDQovSGVpZ2h0IDY0MDANCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMTUgMCBvYmoNCg0KPDwgL1R5cGUgL1BhZ2UKL0dpZHRoIDMyMA0KL0hoZWlnaHQgNjQwDQovSGVpZ2h0RGF0ZSAxMDE5OQ0KL1dpZHRoRGF0ZSAzMTAwDQovSGVpZ2h0Q29sb3IgKCAwIDAgMCAwKQ0KL1dpZHRoQ29sb3IgKCAwIDAgMCAwKQ0KL0xlbmd0aCAxMDE5OQ0KL0ZvbnQgL0lJR1QNCi9XaWR0aCAzMTAwDQovSGVpZ2h0IDY0MDANCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMTYgMCBvYmoNCg0KPDwgL1R5cGUgL1BhZ2UNCi9QYXJlbnQgNiAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMTcgMCBvYmoNCg0KPDwgL1R5cGUgL1BhZ2UNCi9QYXJlbnQgNyAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMTggMCBvYmoNCg0KPDwgL1R5cGUgL1BhZ2UNCi9QYXJlbnQgOCAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMTkgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjAgMCBvYmoNCg0KPDwgL1R5cGUgL1RleHQNCi9CYXNlRnJlcXVlbmN5IDc1DQovQmFzZUZvbnQgL0hlbHZldGljYQ0KL0VuY29kaW5nIC9XaW5BbnNpRW5jb2RpbmcNCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KMjEgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjIgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjMgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjQgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjUgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjYgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjcgMCBvYmoNCg0KDQplbmRvYmoNCg0KMjggMCBvYmoNCg0KDQplbmRvYmoNCg0KMjkgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzAgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzEgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzIgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzMgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzQgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzUgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzYgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzcgMCBvYmoNCg0KDQplbmRvYmoNCg0KMzggMCBvYmoNCg0KDQplbmRvYmoNCg0KMzkgMCBvYmoNCg0KDQplbmRvYmoNCg0KNDAgMCBvYmoNCg0KDQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQo0MSAwIG9iag0KDQpbL1BERiAvVGV4dF0NCmVuZG9iag0KDQo0MiAwIG9iag0KDQo8PA0KL1R5cGUgL0ZvbnQNCi9GMSAxMSAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KNDQgMCBvYmoNCg0KPDwgL1R5cGUgL01lZGlhQm94IFsvQmFzZUZvbnQgL0hlbHZldGljYS9UaW1lcy1zcGFjZS9UZXh0XQ0KL0ZvbnREZXNjcmlwdGlvbiBbL1BERiAvVGV4dF0NCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQo0NSAwIG9iag0KDQpbL1BERiAvVGV4dF0NCmVuZG9iag0KDQo0NiAwIG9iag0KDQo8PA0KL1R5cGUgL0ZvbnQNCi9GMSAxMiAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQo0NyAwIG9iag0KDQo8PA0KL1R5cGUgL01lZGlhQm94IFsvQmFzZUZvbnQgL0hlbHZldGljYS9UaW1lcy1zcGFjZS9UZXh0XQ0KL0ZvbnREZXNjcmlwdGlvbiBbL1BERiAvVGV4dF0NCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQo0OCAwIG9iag0KDQo8PA0KL1R5cGUgL0ZvbnQNCi9GMSAxMyAwIFINCj4+DQplbmRvYmoNCg0KDQplbmRvYmoNCg0KDQplbmRvYmoNCg0KDQoNCmVuZG9iag0KDQoNCiUlRU9GCg==",
    "chunk_index": 0,
    "chunk_count": 1,
    "is_last_chunk": true
  }
}
```

4. **创建目录**：
```json
{
  "command": "create_directory",
  "parameters": {
    "session_id": "session_123",
    "parent_id": "",
    "dir_name": "工作文档"
  }
}
```

5. **登出**：
```json
{
  "command": "logout",
  "parameters": {
    "session_id": "session_123"
  }
}
```
