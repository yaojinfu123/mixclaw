package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mixclaw/sandbox/pkg/config"
)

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
	Type     string `json:"type"`
	Function struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Parameters  struct {
			Type       string                 `json:"type"`
			Properties map[string]interface{} `json:"properties"`
			Required   []string               `json:"required"`
		} `json:"parameters"`
	} `json:"function"`
}

type ChatRequest struct {
	Model    string        `json:"model"`
	Messages []ChatMessage `json:"messages"`
	Tools    []ToolDef     `json:"tools,omitempty"`
}

type ChatResponse struct {
	Model  string `json:"model"`
	Choices []struct {
		Index        int         `json:"index"`
		Message      ChatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type AgentChatResponse struct {
	Success    bool   `json:"success"`
	Response   string `json:"response,omitempty"`
	Error      string `json:"error,omitempty"`
	ToolUsed   string `json:"tool_used,omitempty"`
	ToolInput  string `json:"tool_input,omitempty"`
	ToolOutput string `json:"tool_output,omitempty"`
}

type AgentService struct {
	cfg       *config.Config
	llm       *LLMClient
	sandbox   *SandboxClient
}

type LLMClient struct {
	config config.LLMConfig
	client *http.Client
}

type SandboxClient struct {
	baseURL string
	client  *http.Client
}

func NewAgentService(cfg *config.Config) *AgentService {
	return &AgentService{
		cfg:     cfg,
		llm:     NewLLMClient(cfg.Agent.LLM),
		sandbox: NewSandboxClient("http://localhost:8080"),
	}
}

func NewLLMClient(config config.LLMConfig) *LLMClient {
	return &LLMClient{
		config: config,
		client: &http.Client{Timeout: 60 * time.Second},
	}
}

func NewSandboxClient(baseURL string) *SandboxClient {
	return &SandboxClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 120 * time.Second},
	}
}

func (c *LLMClient) Chat(messages []ChatMessage, tools []ToolDef) (*ChatResponse, error) {
	req := ChatRequest{
		Model:    c.config.Model,
		Messages: messages,
		Tools:    tools,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	httpReq, err := http.NewRequest("POST", c.config.APIBase+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.config.APIKey)

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error: %s", string(respBody))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(respBody, &chatResp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}

	return &chatResp, nil
}

func (a *AgentService) Chat(ctx context.Context, userMessage string) *AgentChatResponse {
	tools := a.getTools()
	
	messages := []ChatMessage{
		{
			Role: "system",
			Content: `你是一个代码执行助手。你可以使用以下工具来帮助用户：
- run_code: 执行代码（Python、JavaScript、Go、Java、Bash）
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
		return &AgentChatResponse{Success: false, Error: fmt.Sprintf("LLM调用失败: %v", err)}
	}

	if len(resp.Choices) == 0 {
		return &AgentChatResponse{Success: false, Error: "LLM返回空响应"}
	}

	choice := resp.Choices[0]
	
	if choice.FinishReason == "tool_calls" && len(choice.Message.ToolCalls) > 0 {
		toolCall := choice.Message.ToolCalls[0]
		return a.executeToolCall(ctx, toolCall, messages)
	}

	return &AgentChatResponse{
		Success:  true,
		Response: choice.Message.Content,
	}
}

func (a *AgentService) executeToolCall(ctx context.Context, toolCall ToolCall, messages []ChatMessage) *AgentChatResponse {
	result := &AgentChatResponse{
		Success:   true,
		ToolUsed:  toolCall.Function.Name,
		ToolInput: toolCall.Function.Arguments,
	}

	var args map[string]interface{}
	if err := json.Unmarshal([]byte(toolCall.Function.Arguments), &args); err != nil {
		result.Error = fmt.Sprintf("解析工具参数失败: %v", err)
		return result
	}

	var output string
	var err error

	switch toolCall.Function.Name {
	case "run_code":
		output, err = a.runCode(ctx, args)
	case "run_bash":
		output, err = a.runBash(ctx, args)
	default:
		result.Error = fmt.Sprintf("未知工具: %s", toolCall.Function.Name)
		return result
	}

	if err != nil {
		result.ToolOutput = fmt.Sprintf("错误: %v", err)
	} else {
		result.ToolOutput = output
	}

	messages = append(messages, ChatMessage{
		Role:      "assistant",
		ToolCalls: []ToolCall{toolCall},
	})

	messages = append(messages, ChatMessage{
		Role:    "tool",
		Content: result.ToolOutput,
	})

	summaryResp, err := a.llm.Chat(messages, nil)
	if err != nil {
		result.Response = result.ToolOutput
		return result
	}

	if len(summaryResp.Choices) > 0 {
		result.Response = summaryResp.Choices[0].Message.Content
	}

	return result
}

func (a *AgentService) getTools() []ToolDef {
	return []ToolDef{
		{
			Type: "function",
			Function: struct {
				Name        string                 `json:"name"`
				Description string                 `json:"description"`
				Parameters  struct {
					Type       string                 `json:"type"`
					Properties map[string]interface{} `json:"properties"`
					Required   []string               `json:"required"`
				} `json:"parameters"`
			}{
				Name:        "run_code",
				Description: "执行代码并返回结果",
				Parameters: struct {
					Type       string                 `json:"type"`
					Properties map[string]interface{} `json:"properties"`
					Required   []string               `json:"required"`
				}{
					Type: "object",
					Properties: map[string]interface{}{
						"language": map[string]interface{}{
							"type":        "string",
							"enum":        []string{"python", "javascript", "go", "java", "bash"},
							"description": "编程语言",
						},
						"code": map[string]interface{}{
							"type":        "string",
							"description": "要执行的代码",
						},
					},
					Required: []string{"language", "code"},
				},
			},
		},
		{
			Type: "function",
			Function: struct {
				Name        string                 `json:"name"`
				Description string                 `json:"description"`
				Parameters  struct {
					Type       string                 `json:"type"`
					Properties map[string]interface{} `json:"properties"`
					Required   []string               `json:"required"`
				} `json:"parameters"`
			}{
				Name:        "run_bash",
				Description: "执行Shell命令",
				Parameters: struct {
					Type       string                 `json:"type"`
					Properties map[string]interface{} `json:"properties"`
					Required   []string               `json:"required"`
				}{
					Type: "object",
					Properties: map[string]interface{}{
						"command": map[string]interface{}{
							"type":        "string",
							"description": "要执行的Shell命令",
						},
					},
					Required: []string{"command"},
				},
			},
		},
	}
}

func (a *AgentService) runCode(ctx context.Context, args map[string]interface{}) (string, error) {
	language, _ := args["language"].(string)
	code, _ := args["code"].(string)

	if language == "" || code == "" {
		return "", fmt.Errorf("缺少必要参数")
	}

	reqBody := map[string]interface{}{
		"language": language,
		"code":     code,
	}

	return a.sandbox.Call(ctx, "/execute", reqBody)
}

func (a *AgentService) runBash(ctx context.Context, args map[string]interface{}) (string, error) {
	command, _ := args["command"].(string)

	if command == "" {
		return "", fmt.Errorf("缺少必要参数")
	}

	reqBody := map[string]interface{}{
		"language": "bash",
		"code":     command,
	}

	return a.sandbox.Call(ctx, "/execute", reqBody)
}

func (c *SandboxClient) Call(ctx context.Context, path string, body interface{}) (string, error) {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.baseURL+path, bytes.NewReader(jsonBody))
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	var result struct {
		Success bool   `json:"success"`
		Data    struct {
			Stdout   string `json:"stdout"`
			Stderr   string `json:"stderr"`
			ExitCode int    `json:"exit_code"`
		} `json:"data"`
		Error string `json:"error"`
	}

	if err := json.Unmarshal(respBody, &result); err != nil {
		return string(respBody), nil
	}

	if !result.Success {
		return "", fmt.Errorf(result.Error)
	}

	output := result.Data.Stdout
	if result.Data.Stderr != "" {
		output += "\n" + result.Data.Stderr
	}

	return output, nil
}
