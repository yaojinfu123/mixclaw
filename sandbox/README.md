# MixClaw Sandbox

基于 Docker 的代码执行沙箱系统，支持多语言代码执行和 Agent 集成。

## 📁 项目结构

```
sandbox/
├── cmd/                    # 应用入口
│   ├── sandbox/           # Sandbox 核心服务入口
│   ├── agent/             # Agent 服务入口
│   └── ui/                # UI 服务入口
├── services/              # 业务服务
│   ├── sandbox/           # Sandbox 核心逻辑
│   │   ├── container.go   # 容器管理
│   │   ├── pool.go        # 容器池
│   │   ├── session.go     # 会话管理
│   │   ├── scaler.go      # 自动扩缩容
│   │   ├── monitor.go     # 监控指标
│   │   ├── template.go    # 语言模板
│   │   ├── handler.go     # gRPC 处理器
│   │   ├── router.go      # HTTP 路由
│   │   └── ...
│   ├── agent/             # Agent 服务逻辑
│   │   ├── service.go     # Agent 服务
│   │   ├── adapter.go     # Agent 适配器
│   │   └── client.go      # Sandbox 客户端
│   └── ui/                # UI 服务
│       └── html.go        # HTML 模板
├── pkg/                   # 公共包
│   ├── config/            # 配置管理
│   ├── model/             # 数据模型
│   ├── llm/               # LLM 客户端
│   │   ├── client.go      # LLM 客户端
│   │   └── config.go      # LLM 配置
│   └── logger/            # 日志管理
│       └── agent.go       # Agent 日志
├── web/                   # 前端资源
│   ├── static/            # 静态文件
│   └── templates/         # 模板文件
├── docker/                # Docker 相关
│   ├── Dockerfile.*       # 各语言 Dockerfile
│   └── docker-compose.yml
├── scripts/               # 脚本文件
│   ├── build-images.ps1   # 构建镜像
│   └── start-services.ps1 # 启动服务
├── bin/                   # 编译输出
├── logs/                  # 日志文件
├── config.yaml            # 配置文件
├── go.mod                 # Go 模块
└── README.md              # 说明文档
```

## 🚀 服务说明

### 1. Sandbox 核心服务 (端口: 50051/8081)
- **gRPC 端口**: 50051
- **HTTP 端口**: 8081
- **功能**: 容器管理、代码执行、会话管理
- **特点**: 独立部署，可被多个 Agent 调用

### 2. Agent 服务 (端口: 8081)
- **HTTP 端口**: 8081
- **功能**: LLM 集成、自然语言处理、工具调用
- **特点**: 调用 Sandbox gRPC 服务执行代码

### 3. UI 服务 (端口: 3000)
- **HTTP 端口**: 3000
- **功能**: 用户界面、主题切换
- **特点**: 调用 Agent HTTP API

## 🎨 UI 主题

支持三种主题模式：
- ☀️ **白天模式**: 明亮清新的界面
- 🌙 **暗夜模式**: 深色护眼界面（默认）
- 📖 **护眼模式**: 米黄色护眼界面

主题选择会自动保存到浏览器本地存储。

## ⚡ 快速开始

### 1. 编译服务

```bash
# 编译所有服务
go build -o bin/sandbox.exe ./cmd/sandbox
go build -o bin/agent.exe ./cmd/agent
go build -o bin/ui.exe ./cmd/ui
```

### 2. 启动服务

#### 方式一：使用启动脚本
```powershell
.\scripts\start-services.ps1
```

#### 方式二：分别启动
```bash
# 终端 1: 启动 Sandbox
.\bin\sandbox.exe config.yaml

# 终端 2: 启动 Agent
.\bin\agent.exe config.yaml

# 终端 3: 启动 UI
.\bin\ui.exe 3000
```

### 3. 访问界面

打开浏览器访问: **http://localhost:8081**

## ⚙️ 配置说明

编辑 `config.yaml` 文件：

```yaml
server:
  http_port: 8081
  grpc_port: 50051

agent:
  enabled: true
  llm:
    model: "deepseek-chat"
    api_key: "your-api-key"
    api_base: "https://api.deepseek.com"

log:
  agent_log_path: "logs/agent.log"
  agent_log_max_entries: 1000
```

## 📡 API 接口

### Sandbox API (端口: 8081)

#### GET /health
健康检查

#### POST /execute
执行代码

```json
{
  "language": "python",
  "code": "print('Hello, World!')"
}
```

### Agent API (端口: 8081)

#### POST /agent/chat
发送消息给 Agent

```json
{
  "message": "用Python计算斐波那契数列前10项"
}
```

#### GET /agent/logs
获取 Agent 日志

## 🔧 开发指南

### 添加新的语言支持

1. 在 `config.yaml` 中添加镜像配置
2. 在 `docker/` 创建对应的 Dockerfile
3. 构建并推送镜像

### 扩展 Agent 功能

1. 在 `services/agent/service.go` 中添加新的工具定义
2. 实现工具执行逻辑
3. 更新 UI 界面

## 📊 监控指标

访问 `http://localhost:8081/metrics` 查看 Prometheus 指标。

## 📝 日志

- **位置**: `logs/agent.log`
- **格式**: JSON 格式
- **内容**: 用户输入、LLM 请求/响应、工具执行、沙箱操作

## 🐳 Docker 镜像

```bash
# 构建所有镜像
.\scripts\build-images.ps1

# 或单独构建
docker build -f docker/Dockerfile.all-in-one -t mixclaw/sandbox-all-in-one:latest .
```

## 📄 许可证

MIT License
