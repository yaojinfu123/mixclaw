package sandbox

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/mixclaw/sandbox/pkg/config"
	"github.com/mixclaw/sandbox/pkg/model"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Router HTTP 路由管理器，提供 RESTful API 接口。
//
// 职责：
//   - 注册 HTTP 路由和处理函数
//   - 提供 CORS 跨域支持
//   - 处理代码执行、文件操作、沙箱管理等请求
//   - 提供 WebSocket 升级支持（预留）
//
// 并发安全：Router 本身不保存请求相关的状态，可安全并发处理多个请求。
type Router struct {
	handler   *SandboxHandler    // gRPC 处理器（用于复用逻辑）
	pool      *ContainerPool     // 容器池管理器
	session   *SessionManager    // 会话管理器
	agent     *AgentAdapter      // Agent 适配器
	monitor   *MonitorManager    // 监控管理器
	container *ContainerManager  // 容器操作管理器
	template  *TemplateManager   // 语言模板管理器
	cfg       *config.Config     // 全局配置

	upgrader websocket.Upgrader  // WebSocket 升级器
}

// NewRouter 创建 HTTP 路由管理器实例。
//
// 参数说明：
//   - handler: gRPC 处理器
//   - pool: 容器池管理器
//   - session: 会话管理器
//   - agent: Agent 适配器
//   - monitor: 监控管理器
//   - cm: 容器操作管理器
//   - cfg: 全局配置
//
// 返回值：HTTP 路由管理器实例。
func NewRouter(handler *SandboxHandler, pool *ContainerPool, session *SessionManager, agent *AgentAdapter, monitor *MonitorManager, cm *ContainerManager, cfg *config.Config) *Router {
	return &Router{
		handler:   handler,
		pool:      pool,
		session:   session,
		agent:     agent,
		monitor:   monitor,
		container: cm,
		template:  NewTemplateManager(cfg),
		cfg:       cfg,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
	}
}

// SetupRoutes 注册所有 HTTP 路由。
//
// 参数说明：
//   - mux: HTTP 路由复用器
//
// 路由列表：
//   - GET  /              : 服务状态
//   - POST /execute       : 执行代码
//   - GET  /sandboxes     : 列出沙箱
//   - POST /sandboxes     : 创建沙箱
//   - GET  /sandboxes/:id : 获取沙箱状态
//   - DEL  /sandboxes/:id : 销毁沙箱
//   - POST /files/read    : 读取文件
//   - POST /files/write   : 写入文件
//   - GET  /tools         : 获取工具列表
//   - GET  /health        : 健康检查
//   - GET  /metrics       : Prometheus 指标（如果启用）
func (r *Router) SetupRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", r.handleIndex)
	mux.HandleFunc("/execute", r.corsMiddleware(r.handleExecute))
	mux.HandleFunc("/sandboxes", r.corsMiddleware(r.handleSandboxes))
	mux.HandleFunc("/sandboxes/", r.corsMiddleware(r.handleSandboxByID))
	mux.HandleFunc("/files/read", r.corsMiddleware(r.handleFileRead))
	mux.HandleFunc("/files/write", r.corsMiddleware(r.handleFileWrite))
	mux.HandleFunc("/tools", r.corsMiddleware(r.handleTools))
	mux.HandleFunc("/health", r.corsMiddleware(r.handleHealth))

	// Prometheus 指标端点
	if r.cfg.Monitor.Enabled {
		mux.Handle(r.cfg.Monitor.MetricsPath, promhttp.Handler())
	}
}

// corsMiddleware CORS 跨域中间件。
//
// 参数说明：
//   - next: 下一个处理函数
//
// 返回值：包装后的处理函数。
//
// 功能：
//   - 设置 Access-Control-Allow-Origin: *
//   - 设置允许的方法: GET, POST, PUT, DELETE, OPTIONS
//   - 设置允许的头部: Content-Type, Authorization
//   - 处理 OPTIONS 预检请求
func (r *Router) corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		// 处理预检请求
		if req.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, req)
	}
}

// handleIndex 处理根路径请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 返回值：返回服务运行状态文本。
func (r *Router) handleIndex(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/" {
		http.NotFound(w, req)
		return
	}
	w.Write([]byte("Sandbox Service Running"))
}

// handleExecute 处理代码执行请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 请求体：
//   - sandbox_id: 沙箱 ID（可选，不提供则自动创建）
//   - code: 要执行的代码
//   - language: 编程语言（默认 python）
//   - timeout: 超时时间（秒）
//
// 返回值：
//   - success: 是否成功
//   - output: 执行输出
//   - exit_code: 退出码
//   - sandbox_id: 沙箱 ID
//   - error: 错误信息（如果有）
//
// 执行流程：
//  1. 解析请求参数
//  2. 获取或创建沙箱
//  3. 将代码写入容器（使用 Base64 编码避免特殊字符问题）
//  4. 执行代码
//  5. 返回结果
func (r *Router) handleExecute(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Step 1: 解析请求体
	var body struct {
		SandboxID string `json:"sandbox_id"`
		Code      string `json:"code"`
		Language  string `json:"language"`
		Timeout   int    `json:"timeout"`
	}

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Step 2: 校验参数
	if body.Code == "" {
		http.Error(w, "Code is required", http.StatusBadRequest)
		return
	}

	language := body.Language
	if language == "" {
		language = "python"
	}

	// Step 3: 获取或创建沙箱
	var inst *model.ContainerInstance
	var ok bool

	if body.SandboxID != "" {
		inst, ok = r.pool.GetSandbox(body.SandboxID)
		if !ok {
			http.Error(w, "Sandbox not found", http.StatusNotFound)
			return
		}
	} else {
		var err error
		inst, err = r.pool.Acquire(req.Context(), language, "")
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to acquire sandbox: %v", err), http.StatusInternalServerError)
			return
		}
	}

	// Step 4: 获取语言模板
	tmpl, ok := r.template.GetTemplate(language)
	if !ok {
		http.Error(w, fmt.Sprintf("Unsupported language: %s", language), http.StatusBadRequest)
		return
	}

	// Step 5: 设置超时
	timeout := body.Timeout
	if timeout <= 0 {
		timeout = r.cfg.Security.ExecutionTimeout
	}

	ctx, cancel := context.WithTimeout(req.Context(), time.Duration(timeout)*time.Second)
	defer cancel()

	// Step 6: 写入代码文件（使用 Base64 编码）
	tempFile := r.cfg.Docker.WorkDir + "/code" + tmpl.FileExtension
	encodedCode := base64.StdEncoding.EncodeToString([]byte(body.Code))
	writeCmd := []string{"sh", "-c", fmt.Sprintf("echo '%s' | base64 -d > %s", encodedCode, tempFile)}

	_, _, _, writeErr := r.container.ExecInContainer(ctx, inst.ContainerID, writeCmd)
	if writeErr != nil {
		http.Error(w, fmt.Sprintf("Failed to write code: %v", writeErr), http.StatusInternalServerError)
		return
	}

	// Step 7: 执行代码
	stdout, stderr, exitCode, execErr := r.container.ExecInContainer(ctx, inst.ContainerID, tmpl.RunCommand)

	// Step 8: 构建输出
	output := fmt.Sprintf("退出码: %d\n\n=== 输出 ===\n%s", exitCode, stdout)
	if stderr != "" {
		output += "\n\n=== 错误 ===\n" + stderr
	}

	// Step 9: 返回响应
	response := map[string]interface{}{
		"success":    execErr == nil && exitCode == 0,
		"output":     output,
		"exit_code":  exitCode,
		"sandbox_id": inst.SandboxID,
	}

	if execErr != nil {
		response["error"] = execErr.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleFileRead 处理文件读取请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 请求体：
//   - sandbox_id: 沙箱 ID
//   - file_path: 文件路径
//
// 返回值：
//   - success: 是否成功
//   - content: 文件内容
func (r *Router) handleFileRead(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Step 1: 解析请求体
	var body struct {
		SandboxID string `json:"sandbox_id"`
		FilePath  string `json:"file_path"`
	}

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Step 2: 获取沙箱
	inst, ok := r.pool.GetSandbox(body.SandboxID)
	if !ok {
		http.Error(w, "Sandbox not found", http.StatusNotFound)
		return
	}

	// Step 3: 读取文件
	content, err := r.container.ReadFileFromContainer(req.Context(), inst.ContainerID, body.FilePath)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to read file: %v", err), http.StatusInternalServerError)
		return
	}

	// Step 4: 返回响应
	response := map[string]interface{}{
		"success": true,
		"content": string(content),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleFileWrite 处理文件写入请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 请求体：
//   - sandbox_id: 沙箱 ID
//   - file_path: 文件路径
//   - content: 文件内容
//
// 返回值：
//   - success: 是否成功
//   - message: 操作结果消息
func (r *Router) handleFileWrite(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Step 1: 解析请求体
	var body struct {
		SandboxID string `json:"sandbox_id"`
		FilePath  string `json:"file_path"`
		Content   string `json:"content"`
	}

	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Step 2: 获取沙箱
	inst, ok := r.pool.GetSandbox(body.SandboxID)
	if !ok {
		http.Error(w, "Sandbox not found", http.StatusNotFound)
		return
	}

	// Step 3: 写入文件
	err := r.container.WriteFileToContainer(req.Context(), inst.ContainerID, body.FilePath, []byte(body.Content))
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to write file: %v", err), http.StatusInternalServerError)
		return
	}

	// Step 4: 返回响应
	response := map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("File written: %s", body.FilePath),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSandboxes 处理沙箱列表和创建请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 支持的方法：
//   - POST: 创建新沙箱
//   - GET: 列出所有沙箱
func (r *Router) handleSandboxes(w http.ResponseWriter, req *http.Request) {
	if req.Method == http.MethodPost {
		r.createSandbox(w, req)
		return
	}
	if req.Method == http.MethodGet {
		r.listSandboxes(w, req)
		return
	}
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// handleSandboxByID 处理单个沙箱的查询和删除请求。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 支持的方法：
//   - GET: 获取沙箱状态
//   - DELETE: 销毁沙箱
func (r *Router) handleSandboxByID(w http.ResponseWriter, req *http.Request) {
	// 提取沙箱 ID
	id := strings.TrimPrefix(req.URL.Path, "/sandboxes/")
	if id == "" {
		http.NotFound(w, req)
		return
	}

	if req.Method == http.MethodGet {
		r.getSandbox(w, req, id)
		return
	}
	if req.Method == http.MethodDelete {
		r.destroySandbox(w, req, id)
		return
	}
	http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
}

// createSandbox 创建新沙箱。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 请求体：
//   - language: 编程语言（默认 python）
//
// 返回值：
//   - success: 是否成功
//   - sandbox_id: 沙箱 ID
//   - language: 语言类型
//   - container_id: 容器 ID
//   - status: 状态
func (r *Router) createSandbox(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Language string `json:"language"`
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	language := body.Language
	if language == "" {
		language = "python"
	}

	inst, err := r.pool.Acquire(req.Context(), language, "")
	if err != nil {
		http.Error(w, fmt.Sprintf("Create sandbox failed: %v", err), http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success":      true,
		"sandbox_id":   inst.SandboxID,
		"language":     inst.Language,
		"container_id": inst.ContainerID,
		"status":       "running",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// listSandboxes 列出所有沙箱。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 返回值：
//   - success: 是否成功
//   - sandboxes: 沙箱列表
//   - total: 总数
func (r *Router) listSandboxes(w http.ResponseWriter, req *http.Request) {
	instances := r.pool.ListSandboxes("", "")
	var sandboxes []map[string]interface{}
	for _, inst := range instances {
		sandboxes = append(sandboxes, map[string]interface{}{
			"sandbox_id":   inst.SandboxID,
			"language":     inst.Language,
			"container_id": inst.ContainerID,
			"status":       inst.GetState(),
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"sandboxes": sandboxes,
		"total":     len(sandboxes),
	})
}

// getSandbox 获取单个沙箱的状态。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//   - id: 沙箱 ID
//
// 返回值：
//   - sandbox_id: 沙箱 ID
//   - language: 语言类型
//   - container_id: 容器 ID
//   - status: 状态
//   - created_at: 创建时间戳
func (r *Router) getSandbox(w http.ResponseWriter, req *http.Request, id string) {
	inst, ok := r.pool.GetSandbox(id)
	if !ok {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	response := map[string]interface{}{
		"sandbox_id":   inst.SandboxID,
		"language":     inst.Language,
		"container_id": inst.ContainerID,
		"status":       inst.GetState(),
		"created_at":   inst.CreatedAt.Unix(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// destroySandbox 销毁指定的沙箱。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//   - id: 沙箱 ID
//
// 返回值：成功时返回 204 No Content。
func (r *Router) destroySandbox(w http.ResponseWriter, req *http.Request, id string) {
	if err := r.pool.Destroy(req.Context(), id); err != nil {
		http.Error(w, fmt.Sprintf("Destroy sandbox failed: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handleTools 返回可用的工具列表。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 用途：供 LLM Agent 发现可用的工具。
//
// 返回值：工具列表（OpenAI Function Calling 格式）。
func (r *Router) handleTools(w http.ResponseWriter, req *http.Request) {
	tools := []map[string]interface{}{
		{
			"type": "function",
			"function": map[string]interface{}{
				"name":        "run_code",
				"description": "Execute code in sandbox",
				"parameters": map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"code":     map[string]interface{}{"type": "string"},
						"language": map[string]interface{}{"type": "string"},
						"timeout":  map[string]interface{}{"type": "integer"},
					},
					"required": []string{"code", "language"},
				},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tools)
}

// handleHealth 健康检查接口。
//
// 参数说明：
//   - w: HTTP 响应写入器
//   - req: HTTP 请求
//
// 用途：供负载均衡器或监控系统检查服务健康状态。
//
// 返回值：
//   - success: 是否成功
//   - status: 状态描述
//   - message: 状态消息
func (r *Router) handleHealth(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"status":  "healthy",
		"message": "Sandbox service is running",
	})
}
