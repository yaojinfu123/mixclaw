package sandbox

// CodeSubmitRequest 代码提交请求 DTO（数据传输对象）。
//
// 用途：定义代码执行的请求格式，用于 HTTP API 和内部处理。
//
// 字段说明：
//   - SandboxID: 目标沙箱 ID（可选，不提供则自动创建）
//   - Code: 要执行的代码内容
//   - Language: 编程语言类型（如 "python", "javascript"）
//   - Timeout: 执行超时时间（秒）
//   - SessionID: 关联的会话 ID（用于会话隔离）
type CodeSubmitRequest struct {
	SandboxID string `json:"sandbox_id"`
	Code      string `json:"code"`
	Language  string `json:"language"`
	Timeout   int64  `json:"timeout"`
	SessionID string `json:"session_id"`
}

// ExecutionResultResponse 执行结果响应 DTO。
//
// 用途：定义代码执行的响应格式，包含执行结果和元数据。
//
// 字段说明：
//   - ExecutionID: 执行任务唯一标识
//   - SandboxID: 沙箱 ID
//   - Status: 执行状态（如 "success", "error", "timeout"）
//   - ExitCode: 进程退出码
//   - Stdout: 标准输出内容
//   - Stderr: 标准错误输出
//   - ExecutionTimeMs: 执行耗时（毫秒）
//   - Error: 错误信息（如果有）
type ExecutionResultResponse struct {
	ExecutionID     string `json:"execution_id"`
	SandboxID       string `json:"sandbox_id"`
	Status          string `json:"status"`
	ExitCode        int    `json:"exit_code"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	ExecutionTimeMs int64  `json:"execution_time_ms"`
	Error           string `json:"error,omitempty"`
}

// FunctionCallingParams Function Calling 参数 DTO，兼容 OpenAI 格式。
//
// 用途：定义 LLM Function Calling 的参数结构，支持多种操作类型。
//
// 字段说明：
//   - Code: 要执行的代码
//   - Language: 编程语言
//   - Timeout: 超时时间
//   - PackageName: 包名（用于包安装）
//   - FilePath: 文件路径（用于文件操作）
//   - Content: 文件内容
//   - Command: Shell 命令
type FunctionCallingParams struct {
	Code     string `json:"code,omitempty"`
	Language string `json:"language,omitempty"`
	Timeout  int64  `json:"timeout,omitempty"`

	PackageName string `json:"package_name,omitempty"`

	FilePath string `json:"file_path,omitempty"`
	Content  string `json:"content,omitempty"`

	Command string `json:"command,omitempty"`
}

// FunctionCallingTool Function Calling 工具定义，兼容 OpenAI 格式。
//
// 用途：定义 LLM 可调用的工具，供 Agent 发现和使用。
type FunctionCallingTool struct {
	Type     string                  `json:"type"`     // 类型，固定为 "function"
	Function FunctionCallingFunction `json:"function"` // 函数定义
}

// FunctionCallingFunction Function Calling 函数定义。
//
// 用途：描述函数的名称、描述和参数规范。
type FunctionCallingFunction struct {
	Name        string                   `json:"name"`        // 函数名称
	Description string                   `json:"description"` // 函数描述
	Parameters  FunctionCallingParamsDef `json:"parameters"`  // 参数定义
}

// FunctionCallingParamsDef Function Calling 参数定义。
//
// 用途：定义参数的类型、属性和必填字段。
type FunctionCallingParamsDef struct {
	Type       string                            `json:"type"`       // 类型，通常为 "object"
	Properties map[string]FunctionCallingPropDef `json:"properties"` // 属性定义
	Required   []string                          `json:"required"`   // 必填字段列表
}

// FunctionCallingPropDef Function Calling 属性定义。
//
// 用途：定义单个参数的类型、描述和可选的枚举值。
type FunctionCallingPropDef struct {
	Type        string   `json:"type"`                  // 类型（如 "string", "integer"）
	Description string   `json:"description"`           // 描述
	Enum        []string `json:"enum,omitempty"`        // 枚举值（可选）
}

// E2BCreateRequest E2B 兼容创建沙箱请求。
//
// 用途：提供与 E2B API 兼容的请求格式，便于迁移和集成。
//
// 字段说明：
//   - TemplateID: 模板 ID（E2B 概念）
//   - Language: 编程语言
//   - Metadata: 元数据键值对
//   - EnvVars: 环境变量
//   - Timeout: 超时时间
type E2BCreateRequest struct {
	TemplateID string            `json:"templateID,omitempty"`
	Language   string            `json:"language,omitempty"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	EnvVars    map[string]string `json:"envVars,omitempty"`
	Timeout    int64             `json:"timeout,omitempty"`
}

// E2BExecuteRequest E2B 兼容执行代码请求。
//
// 用途：提供与 E2B API 兼容的执行请求格式。
type E2BExecuteRequest struct {
	Code     string `json:"code"`
	Language string `json:"language,omitempty"`
	Timeout  int64  `json:"timeout,omitempty"`
}

// E2BSandboxResponse E2B 兼容沙箱响应。
//
// 用途：提供与 E2B API 兼容的响应格式。
type E2BSandboxResponse struct {
	SandboxID  string            `json:"sandboxID"`
	TemplateID string            `json:"templateID,omitempty"`
	Status     string            `json:"status"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	StartedAt  string            `json:"startedAt"`
}

// WSMessage WebSocket 消息格式。
//
// 用途：定义 WebSocket 通信的消息结构，支持实时交互。
//
// 字段说明：
//   - Type: 消息类型（如 "output", "error", "status"）
//   - Data: 消息内容
//   - SandboxID: 关联的沙箱 ID
//   - Error: 错误信息（如果有）
type WSMessage struct {
	Type      string `json:"type"`
	Data      string `json:"data"`
	SandboxID string `json:"sandbox_id,omitempty"`
	Error     string `json:"error,omitempty"`
}
