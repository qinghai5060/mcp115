# MCP-115Driver 使用示例

本文档提供了使用 MCP-115Driver 插件的详细示例，包括各种编程语言的代码片段和典型使用场景。

## 目录

1. [基础连接示例](#基础连接示例)
2. [认证与会话管理](#认证与会话管理)
3. [文件上传示例](#文件上传示例)
4. [文件下载示例](#文件下载示例)
5. [文件操作示例](#文件操作示例)
6. [高级功能示例](#高级功能示例)

## 基础连接示例

### Python 客户端示例

```python
import json
import requests

class MCP115Client:
    def __init__(self, server_url="http://localhost:8080"):
        self.server_url = server_url
    
    def send_command(self, command, params):
        """发送 MCP 命令到服务器"""
        payload = {
            "command": command,
            "parameters": params
        }
        
        try:
            response = requests.post(
                self.server_url,
                json=payload,
                headers={"Content-Type": "application/json"},
                timeout=30
            )
            response.raise_for_status()
            return response.json()
        except Exception as e:
            print(f"请求失败: {e}")
            return {"success": False, "error_message": str(e)}
```

### JavaScript 客户端示例

```javascript
class MCP115Client {
  constructor(serverUrl = 'http://localhost:8080') {
    this.serverUrl = serverUrl;
  }

  async sendCommand(command, params) {
    try {
      const response = await fetch(this.serverUrl, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: JSON.stringify({
          command: command,
          parameters: params
        })
      });
      
      if (!response.ok) {
        throw new Error(`HTTP error! Status: ${response.status}`);
      }
      
      return await response.json();
    } catch (error) {
      console.error('请求失败:', error);
      return { success: false, error_message: error.message };
    }
  }
}
```

## 认证与会话管理

### 登录示例

```python
# Python 登录示例
client = MCP115Client()
response = client.send_command("login", {
    "username": "your_username",
    "password": "your_password"
})

if response["success"]:
    session_id = response["data"]["session_id"]
    print(f"登录成功! 会话ID: {session_id}")
    # 保存会话ID供后续使用
    save_session_id(session_id)
else:
    print(f"登录失败: {response.get('error_message', '未知错误')}")
```

### 会话管理最佳实践

```python
class SessionManager:
    def __init__(self, mcp_client):
        self.mcp_client = mcp_client
        self.session_id = None
        self.last_activity = 0
    
    def login(self, username, password):
        response = self.mcp_client.send_command("login", {
            "username": username,
            "password": password
        })
        
        if response["success"]:
            self.session_id = response["data"]["session_id"]
            self.last_activity = time.time()
            return True
        return False
    
    def logout(self):
        if self.session_id:
            self.mcp_client.send_command("logout", {
                "session_id": self.session_id
            })
            self.session_id = None
    
    def is_valid(self):
        # 检查会话是否有效（可以通过时间或其他方式）
        return self.session_id is not None
    
    def get_session_id(self):
        if not self.is_valid():
            raise Exception("会话无效或已过期")
        self.last_activity = time.time()
        return self.session_id
```

## 文件上传示例

### 普通文件上传

```python
import base64

def upload_file(client, session_id, file_path, parent_id=""):
    # 读取文件内容
    with open(file_path, "rb") as f:
        file_data = f.read()
    
    # 文件名
    import os
    file_name = os.path.basename(file_path)
    file_size = len(file_data)
    
    # Base64 编码文件数据
    file_data_b64 = base64.b64encode(file_data).decode('utf-8')
    
    # 发送上传请求
    response = client.send_command("upload_file", {
        "session_id": session_id,
        "parent_id": parent_id,
        "file_name": file_name,
        "file_size": file_size,
        "file_data": file_data_b64,
        "chunk_index": 0,
        "chunk_count": 1,
        "is_last_chunk": True
    })
    
    if response["success"]:
        return response["data"].get("file_id")
    else:
        print(f"上传失败: {response.get('error_message')}")
        return None
```

### 大文件分片上传

```python
def upload_large_file(client, session_id, file_path, parent_id="", chunk_size=5*1024*1024):
    """分块上传大文件"""
    import os
    file_name = os.path.basename(file_path)
    file_size = os.path.getsize(file_path)
    
    # 计算分片数
    chunk_count = (file_size + chunk_size - 1) // chunk_size
    file_id = None
    
    with open(file_path, "rb") as f:
        for chunk_index in range(chunk_count):
            # 读取一个分片
            f.seek(chunk_index * chunk_size)
            chunk_data = f.read(chunk_size)
            
            # Base64 编码
            chunk_data_b64 = base64.b64encode(chunk_data).decode('utf-8')
            
            # 判断是否为最后一个分片
            is_last_chunk = (chunk_index == chunk_count - 1)
            
            # 发送上传请求
            response = client.send_command("upload_file", {
                "session_id": session_id,
                "parent_id": parent_id,
                "file_name": file_name,
                "file_size": file_size,
                "file_data": chunk_data_b64,
                "chunk_index": chunk_index,
                "chunk_count": chunk_count,
                "is_last_chunk": is_last_chunk
            })
            
            if not response["success"]:
                print(f"分片 {chunk_index+1}/{chunk_count} 上传失败: {response.get('error_message')}")
                return None
            
            # 最后一个分片会返回文件ID
            if is_last_chunk:
                file_id = response["data"].get("file_id")
            
            print(f"已上传: {chunk_index+1}/{chunk_count}")
    
    return file_id
```

### 快速上传（秒传）

```python
import hashlib

def quick_upload(client, session_id, file_path, parent_id=""):
    """快速上传（秒传）"""
    # 计算文件MD5
    md5_hash = hashlib.md5()
    with open(file_path, "rb") as f:
        # 分块读取计算MD5
        for byte_block in iter(lambda: f.read(4096), b""):
            md5_hash.update(byte_block)
    file_md5 = md5_hash.hexdigest()
    
    # 获取文件信息
    import os
    file_name = os.path.basename(file_path)
    file_size = os.path.getsize(file_path)
    
    # 发送秒传请求
    response = client.send_command("quick_upload", {
        "session_id": session_id,
        "parent_id": parent_id,
        "file_name": file_name,
        "file_size": file_size,
        "file_md5": file_md5
    })
    
    if response["success"]:
        return response["data"].get("file_id")
    else:
        # 秒传失败，可能需要常规上传
        print(f"秒传失败: {response.get('error_message')}")
        return None
```

## 文件下载示例

### 获取下载链接并下载

```python
def download_file(client, session_id, file_id, save_path):
    # 获取下载链接
    response = client.send_command("get_download_link", {
        "session_id": session_id,
        "file_id": file_id
    })
    
    if not response["success"]:
        print(f"获取下载链接失败: {response.get('error_message')}")
        return False
    
    # 提取下载链接和文件名
    data = response["data"]
    download_url = data["download_url"]
    file_name = data.get("file_name", "download.bin")
    file_size = data.get("file_size", 0)
    
    # 下载文件
    import os
    full_save_path = os.path.join(save_path, file_name)
    
    try:
        with requests.get(download_url, stream=True) as r:
            r.raise_for_status()
            with open(full_save_path, 'wb') as f:
                for chunk in r.iter_content(chunk_size=8192):
                    if chunk:  # filter out keep-alive new chunks
                        f.write(chunk)
        return True
    except Exception as e:
        print(f"下载失败: {e}")
        return False
```

### 下载分享文件

```python
def download_shared_file(client, share_code, password, save_path, file_id=None):
    # 获取下载链接
    params = {
        "share_code": share_code
    }
    
    if password:
        params["password"] = password
    
    if file_id:
        params["file_id"] = file_id
    
    response = client.send_command("download_shared_file", params)
    
    if not response["success"]:
        print(f"获取分享文件下载链接失败: {response.get('error_message')}")
        return False
    
    # 提取下载链接和文件名
    data = response["data"]
    download_url = data["download_url"]
    file_name = data.get("file_name", "shared_file.bin")
    
    # 下载文件
    import os
    full_save_path = os.path.join(save_path, file_name)
    
    try:
        with requests.get(download_url, stream=True) as r:
            r.raise_for_status()
            with open(full_save_path, 'wb') as f:
                for chunk in r.iter_content(chunk_size=8192):
                    if chunk:
                        f.write(chunk)
        return True
    except Exception as e:
        print(f"下载失败: {e}")
        return False
```

## 文件操作示例

### 文件列表遍历

```python
def list_files_recursive(client, session_id, parent_id="", depth=0, max_depth=3):
    """递归列出文件和目录"""
    if depth > max_depth:
        return []
    
    # 获取目录内容
    response = client.send_command("list_files", {
        "session_id": session_id,
        "parent_id": parent_id,
        "page": 1,
        "page_size": 100,
        "sort_by": "name",
        "sort_order": "asc"
    })
    
    all_files = []
    
    if response["success"]:
        files = response["data"]["files"]
        all_files.extend(files)
        
        # 递归处理子目录
        for file_info in files:
            if file_info["is_directory"]:
                indent = "  " * (depth + 1)
                print(f"{indent}目录: {file_info['file_name']} ({file_info['file_id']})")
                sub_files = list_files_recursive(
                    client, session_id, 
                    file_info["file_id"], 
                    depth + 1, 
                    max_depth
                )
                all_files.extend(sub_files)
    
    return all_files
```

### 文件搜索示例

```python
def search_files(client, session_id, keyword, file_type=None):
    """搜索文件"""
    params = {
        "session_id": session_id,
        "keyword": keyword,
        "page": 1,
        "page_size": 50
    }
    
    if file_type:
        params["file_type"] = file_type
    
    response = client.send_command("search_files", params)
    
    results = []
    if response["success"]:
        results = response["data"]["files"]
        print(f"找到 {len(results)} 个结果")
    else:
        print(f"搜索失败: {response.get('error_message')}")
    
    return results
```

### 文件批量操作

```python
def batch_move_files(client, session_id, file_ids, target_id):
    """批量移动文件"""
    response = client.send_command("move_files", {
        "session_id": session_id,
        "file_ids": file_ids,
        "target_id": target_id,
        "overwrite": True
    })
    
    if response["success"]:
        data = response["data"]
        print(f"成功移动 {len(data.get('moved_ids', []))} 个文件")
        if data.get('failed_ids'):
            print(f"移动失败 {len(data['failed_ids'])} 个文件")
        return True
    else:
        print(f"移动失败: {response.get('error_message')}")
        return False


def batch_delete_files(client, session_id, file_ids, recursive=True):
    """批量删除文件"""
    response = client.send_command("delete_files", {
        "session_id": session_id,
        "file_ids": file_ids,
        "recursive": recursive
    })
    
    if response["success"]:
        data = response["data"]
        print(f"成功删除 {len(data.get('deleted_ids', []))} 个文件")
        if data.get('failed_ids'):
            print(f"删除失败 {len(data['failed_ids'])} 个文件")
        return True
    else:
        print(f"删除失败: {response.get('error_message')}")
        return False
```

## 高级功能示例

### 文件分享管理

```python
def create_file_share(client, session_id, file_ids, password="", expire_hours=0):
    """创建文件分享"""
    params = {
        "session_id": session_id,
        "file_ids": file_ids,
        "password": password,
        "expire_time": expire_hours,  # 0表示永久
        "download_count": 0,          # 0表示不限制
        "description": "通过MCP-115Driver创建的分享"
    }
    
    response = client.send_command("create_share", params)
    
    if response["success"]:
        share_info = response["data"]["share_info"]
        print(f"分享创建成功!")
        print(f"分享提取码: {share_info['share_code']}")
        print(f"分享URL: {share_info['share_url']}")
        if share_info.get('password'):
            print(f"分享密码: {share_info['password']}")
        return share_info
    else:
        print(f"创建分享失败: {response.get('error_message')}")
        return None


def get_share_files(client, share_code, password=""):
    """获取分享内容"""
    params = {
        "share_code": share_code
    }
    
    if password:
        params["password"] = password
    
    response = client.send_command("list_shared_files", params)
    
    if response["success"]:
        files = response["data"]["files"]
        print(f"分享包含 {len(files)} 个文件/目录")
        return files
    else:
        print(f"获取分享内容失败: {response.get('error_message')}")
        return []
```

### 自动重试机制

```python
def send_command_with_retry(client, command, params, max_retries=3, retry_delay=1):
    """带重试机制的命令发送函数"""
    import time
    retry_count = 0
    last_error = None
    
    while retry_count <= max_retries:
        response = client.send_command(command, params)
        
        if response["success"]:
            return response
        
        last_error = response.get('error_message', '未知错误')
        retry_count += 1
        
        if retry_count <= max_retries:
            print(f"操作失败: {last_error}, {retry_delay}秒后重试 (第{retry_count}/{max_retries}次)")
            time.sleep(retry_delay)
        else:
            print(f"操作失败且已达到最大重试次数: {last_error}")
    
    return {"success": False, "error_message": last_error}
```

### 完整工作流示例

```python
def complete_workflow_example():
    # 1. 初始化客户端
    client = MCP115Client("http://localhost:8080")
    
    # 2. 登录
    login_response = client.send_command("login", {
        "username": "your_username",
        "password": "your_password"
    })
    
    if not login_response["success"]:
        print("登录失败，退出程序")
        return
    
    session_id = login_response["data"]["session_id"]
    print(f"登录成功! 会话ID: {session_id}")
    
    try:
        # 3. 获取根目录内容
        print("\n获取根目录内容:")
        list_response = client.send_command("list_files", {
            "session_id": session_id,
            "parent_id": "",
            "page": 1,
            "page_size": 50
        })
        
        if list_response["success"]:
            for file_info in list_response["data"]["files"]:
                if file_info["is_directory"]:
                    print(f"目录: {file_info['file_name']}")
                else:
                    print(f"文件: {file_info['file_name']} ({file_info['file_size']} 字节)")
        
        # 4. 创建工作目录
        print("\n创建工作目录...")
        create_dir_response = client.send_command("create_directory", {
            "session_id": session_id,
            "parent_id": "",
            "dir_name": f"MCP_Work_{int(time.time())}"
        })
        
        if create_dir_response["success"]:
            work_dir_id = create_dir_response["data"]["dir_id"]
            print(f"工作目录创建成功，ID: {work_dir_id}")
            
            # 5. 上传测试文件
            print("\n创建并上传测试文件...")
            test_file_path = "/tmp/mcp_test.txt"
            with open(test_file_path, "w") as f:
                f.write("This is a test file uploaded via MCP-115Driver.")
            
            file_id = upload_file(client, session_id, test_file_path, work_dir_id)
            if file_id:
                print(f"文件上传成功，ID: {file_id}")
                
                # 6. 获取文件信息
                print("\n获取文件信息...")
                info_response = client.send_command("get_file_info", {
                    "session_id": session_id,
                    "file_id": file_id
                })
                
                if info_response["success"]:
                    file_info = info_response["data"]["file_info"]
                    print(f"文件名: {file_info['file_name']}")
                    print(f"文件大小: {file_info['file_size']} 字节")
                    print(f"文件类型: {file_info['file_type']}")
                
                # 7. 创建分享
                print("\n创建文件分享...")
                create_file_share(client, session_id, [file_id])
    finally:
        # 8. 登出
        print("\n登出系统...")
        client.send_command("logout", {
            "session_id": session_id
        })
        print("工作流程完成")

# 运行示例
if __name__ == "__main__":
    complete_workflow_example()
```

## 错误处理最佳实践

```python
def handle_mcp_error(response, operation_name):
    """统一错误处理函数"""
    if not response["success"]:
        error_message = response.get("error_message", "未知错误")
        
        # 根据错误类型进行不同处理
        if "session not found" in error_message or "session expired" in error_message:
            print(f"{operation_name}失败: 会话无效，请重新登录")
            return False, "SESSION_ERROR"
        elif "file not found" in error_message:
            print(f"{operation_name}失败: 文件不存在")
            return False, "FILE_NOT_FOUND"
        elif "permission denied" in error_message:
            print(f"{operation_name}失败: 权限不足")
            return False, "PERMISSION_DENIED"
        else:
            print(f"{operation_name}失败: {error_message}")
            return False, "UNKNOWN_ERROR"
    
    return True, "SUCCESS"
```
