package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/mixclaw/sandbox/pkg/config"
)

const SANDBOX_URL = "http://localhost:8080"

type LLMClient struct {
	apiKey  string
	apiBase string
	model   string
	client  *http.Client
}

type ChatMessage struct {
	Role      string     `json:"role"`
	Content   string     `json:"content,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type ToolDef struct {
	Type     string       `json:"type"`
	Function FunctionTool `json:"function"`
}

type FunctionTool struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"`
}

type LLMRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Tools    []ToolDef     `json:"tools,omitempty"`
}

type LLMResponse struct {
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Role      string     `json:"role"`
			Content   string     `json:"content"`
			ToolCalls []ToolCall `json:"tool_calls,omitempty"`
		} `json:"message"`
	} `json:"choices"`
}

func NewLLMClient(apiKey, apiBase, model string) *LLMClient {
	return &LLMClient{
		apiKey:  apiKey,
		apiBase: apiBase,
		model:   model,
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

func (c *LLMClient) Chat(messages []ChatMessage, tools []ToolDef) (*LLMResponse, error) {
	req := LLMRequest{
		Model:    c.model,
		Messages: messages,
		Tools:    tools,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", c.apiBase+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var llmResp LLMResponse
	if err := json.NewDecoder(resp.Body).Decode(&llmResp); err != nil {
		return nil, err
	}

	return &llmResp, nil
}

type AgentService struct {
	llm       *LLMClient
	sandboxID string
}

type AgentChatResponse struct {
	Success bool           `json:"success"`
	Data    *AgentChatData `json:"data,omitempty"`
	Error   string         `json:"error,omitempty"`
}

type AgentChatData struct {
	Response   string `json:"response,omitempty"`
	ToolUsed   string `json:"tool_used,omitempty"`
	ToolInput  string `json:"tool_input,omitempty"`
	ToolOutput string `json:"tool_output,omitempty"`
}

func NewAgentService(cfg *config.Config) *AgentService {
	return &AgentService{
		llm: NewLLMClient(cfg.Agent.LLM.APIKey, cfg.Agent.LLM.APIBase, cfg.Agent.LLM.Model),
	}
}

func (a *AgentService) ensureSandbox() error {
	if a.sandboxID != "" {
		return nil
	}

	resp, err := http.Post(SANDBOX_URL+"/sandboxes", "application/json", bytes.NewReader([]byte(`{"language":"python"}`)))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result struct {
		SandboxID string `json:"sandbox_id"`
		Success   bool   `json:"success"`
		Error     string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}

	if !result.Success {
		return fmt.Errorf("create sandbox failed: %s", result.Error)
	}

	a.sandboxID = result.SandboxID
	log.Printf("[Agent] 创建沙箱: %s", a.sandboxID)
	return nil
}

func (a *AgentService) Chat(ctx context.Context, userMessage string) *AgentChatResponse {
	startTime := time.Now()

	log.Printf("[Agent] 收到消息: %s", userMessage)

	if err := a.ensureSandbox(); err != nil {
		log.Printf("[Agent] 创建沙箱失败: %v", err)
		return &AgentChatResponse{Success: false, Error: "创建沙箱失败: " + err.Error()}
	}

	tools := a.getTools()

	messages := []ChatMessage{
		{
			Role: "system",
			Content: `你是一个代码执行助手。你可以使用以下工具来帮助用户：
- run_code: 执行代码（Python、JavaScript、Go、Java、Bash）
- read_file: 读取文件
- write_file: 写入文件
- run_bash: 执行Shell命令

当用户要求执行代码、计算、数据处理等任务时，请调用相应的工具。
执行完工具后，请用自然语言解释结果。`,
		},
		{
			Role:    "user",
			Content: userMessage,
		},
	}

	resp, err := a.llm.Chat(messages, tools)
	if err != nil {
		log.Printf("[Agent] LLM调用失败: %v", err)
		return &AgentChatResponse{Success: false, Error: "LLM调用失败: " + err.Error()}
	}

	if len(resp.Choices) == 0 {
		return &AgentChatResponse{Success: false, Error: "LLM返回空响应"}
	}

	choice := resp.Choices[0]

	if choice.FinishReason == "tool_calls" && len(choice.Message.ToolCalls) > 0 {
		toolCall := choice.Message.ToolCalls[0]
		return a.executeToolCall(ctx, toolCall, messages)
	}

	log.Printf("[Agent] 响应时间: %v", time.Since(startTime))
	return &AgentChatResponse{
		Success: true,
		Data: &AgentChatData{
			Response: choice.Message.Content,
		},
	}
}

func (a *AgentService) executeToolCall(ctx context.Context, toolCall ToolCall, messages []ChatMessage) *AgentChatResponse {
	result := &AgentChatResponse{
		Success: true,
		Data: &AgentChatData{
			ToolUsed:  toolCall.Function.Name,
			ToolInput: toolCall.Function.Arguments,
		},
	}

	log.Printf("[Agent] 执行工具: %s, 参数: %s", toolCall.Function.Name, toolCall.Function.Arguments)

	var args map[string]interface{}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		result.Error = "解析工具参数失败: " + err.Error()
		return result
	}

	var output string
	var err error

	switch toolCall.Function.Name {
	case "run_code":
		output, err = a.runCode(ctx, args)
	case "run_bash":
		output, err = a.runBash(ctx, args)
	case "read_file":
		output, err = a.readFile(ctx, args)
	case "write_file":
		output, err = a.writeFile(ctx, args)
	default:
		result.Error = "未知工具: " + toolCall.Function.Name
		return result
	}

	if err != nil {
		result.Data.ToolOutput = "错误: " + err.Error()
	} else {
		result.Data.ToolOutput = output
	}

	messages = append(messages, ChatMessage{
		Role:      "assistant",
		ToolCalls: []ToolCall{toolCall},
	})

	messages = append(messages, ChatMessage{
		Role:    "tool",
		Content: result.Data.ToolOutput,
	})

	summaryResp, err := a.llm.Chat(messages, nil)
	if err != nil {
		result.Data.Response = result.Data.ToolOutput
		return result
	}

	if len(summaryResp.Choices) > 0 {
		result.Data.Response = summaryResp.Choices[0].Message.Content
	}

	return result
}

func (a *AgentService) runCode(ctx context.Context, args map[string]interface{}) (string, error) {
	code, _ := args["code"].(string)
	language := "python"
	if l, ok := args["language"].(string); ok && l != "" {
		language = l
	}

	reqBody := map[string]interface{}{
		"sandbox_id": a.sandboxID,
		"code":       code,
		"language":   language,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(SANDBOX_URL+"/execute", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Success bool   `json:"success"`
		Output  string `json:"output"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if !result.Success {
		return "", fmt.Errorf("execute failed: %s", result.Error)
	}

	return result.Output, nil
}

func (a *AgentService) runBash(ctx context.Context, args map[string]interface{}) (string, error) {
	command, _ := args["command"].(string)
	if command == "" {
		return "", fmt.Errorf("缺少命令参数")
	}

	reqBody := map[string]interface{}{
		"sandbox_id": a.sandboxID,
		"code":       command,
		"language":   "bash",
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(SANDBOX_URL+"/execute", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Success bool   `json:"success"`
		Output  string `json:"output"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if !result.Success {
		return "", fmt.Errorf("execute bash failed: %s", result.Error)
	}

	return result.Output, nil
}

func (a *AgentService) readFile(ctx context.Context, args map[string]interface{}) (string, error) {
	filePath, _ := args["file_path"].(string)
	if filePath == "" {
		return "", fmt.Errorf("缺少文件路径参数")
	}

	reqBody := map[string]interface{}{
		"sandbox_id": a.sandboxID,
		"file_path":  filePath,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(SANDBOX_URL+"/files/read", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Success bool   `json:"success"`
		Content string `json:"content"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if !result.Success {
		return "", fmt.Errorf("read file failed: %s", result.Error)
	}

	return result.Content, nil
}

func (a *AgentService) writeFile(ctx context.Context, args map[string]interface{}) (string, error) {
	filePath, _ := args["file_path"].(string)
	content, _ := args["content"].(string)
	if filePath == "" {
		return "", fmt.Errorf("缺少文件路径参数")
	}

	reqBody := map[string]interface{}{
		"sandbox_id": a.sandboxID,
		"file_path":  filePath,
		"content":    content,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(SANDBOX_URL+"/files/write", "application/json", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Error   string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if !result.Success {
		return "", fmt.Errorf("write file failed: %s", result.Error)
	}

	return result.Message, nil
}

func (a *AgentService) getTools() []ToolDef {
	return []ToolDef{
		{
			Type: "function",
			Function: FunctionTool{
				Name:        "run_code",
				Description: "在沙箱中执行代码并返回结果。支持 Python、JavaScript、Go、Java、Bash。",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"code": map[string]interface{}{
							"type":        "string",
							"description": "要执行的代码",
						},
						"language": map[string]interface{}{
							"type":        "string",
							"description": "编程语言",
							"enum":        []string{"python", "javascript", "go", "java", "bash"},
						},
					},
					"required": []string{"code"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionTool{
				Name:        "run_bash",
				Description: "在沙箱中执行Shell命令",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"command": map[string]interface{}{
							"type":        "string",
							"description": "要执行的Shell命令",
						},
					},
					"required": []string{"command"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionTool{
				Name:        "read_file",
				Description: "从沙箱中读取文件内容",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"file_path": map[string]interface{}{
							"type":        "string",
							"description": "文件路径",
						},
					},
					"required": []string{"file_path"},
				},
			},
		},
		{
			Type: "function",
			Function: FunctionTool{
				Name:        "write_file",
				Description: "向沙箱中写入文件",
				Parameters: map[string]interface{}{
					"type": "object",
					"properties": map[string]interface{}{
						"file_path": map[string]interface{}{
							"type":        "string",
							"description": "文件路径",
						},
						"content": map[string]interface{}{
							"type":        "string",
							"description": "文件内容",
						},
					},
					"required": []string{"file_path", "content"},
				},
			},
		},
	}
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.Println("[Agent] Agent 服务启动...")

	configPath := "config.yaml"
	if len(os.Args) > 1 {
		configPath = os.Args[1]
	}

	cfg, err := config.LoadConfig(configPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	config.SetGlobalConfig(cfg)

	if !cfg.Agent.Enabled {
		log.Fatal("Agent 服务未启用，请在配置中设置 agent.enabled = true")
	}

	if cfg.Agent.LLM.APIKey == "" {
		log.Fatal("LLM API Key 未配置，请设置 agent.llm.api_key")
	}

	log.Printf("[Agent] 配置加载成功: HTTP=8082")
	log.Printf("[Agent] LLM 模型: %s", cfg.Agent.LLM.Model)

	agentSvc := NewAgentService(cfg)

	mux := http.NewServeMux()
	mux.HandleFunc("/agent/chat", corsMiddleware(handleAgentChat(agentSvc)))
	mux.HandleFunc("/agent/logs", corsMiddleware(handleAgentLogs()))
	mux.HandleFunc("/health", corsMiddleware(handleHealth))

	log.Printf("[Agent] HTTP 服务启动在端口 8082")
	if err := http.ListenAndServe(":8082", mux); err != nil {
		log.Fatalf("HTTP 服务启动失败: %v", err)
	}
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"service": "agent",
		"time":    time.Now().Format(time.RFC3339),
	})
}

func handleAgentChat(svc *AgentService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Message string `json:"message"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "请求解析失败", http.StatusBadRequest)
			return
		}

		if req.Message == "" {
			http.Error(w, "消息不能为空", http.StatusBadRequest)
			return
		}

		result := svc.Chat(r.Context(), req.Message)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}
}

func handleAgentLogs() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"data": map[string]interface{}{
				"entries": []interface{}{},
				"message": "日志功能已迁移到独立服务",
			},
		})
	}
}
