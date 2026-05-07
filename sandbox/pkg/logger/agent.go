package sandbox

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type LogLevel string

const (
	LogLevelInfo  LogLevel = "INFO"
	LogLevelError LogLevel = "ERROR"
	LogLevelDebug LogLevel = "DEBUG"
)

type LogEntry struct {
	Timestamp   string                 `json:"timestamp"`
	Level       LogLevel               `json:"level"`
	Category    string                 `json:"category"`
	Message     string                 `json:"message"`
	RequestID   string                 `json:"request_id,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
	Duration    int64                  `json:"duration_ms,omitempty"`
}

type AgentLogger struct {
	mu        sync.RWMutex
	file      *os.File
	logPath   string
	entries   []LogEntry
	maxSize   int
	enabled   bool
}

var agentLogger *AgentLogger

func InitAgentLogger(logPath string, maxSize int) error {
	if logPath == "" {
		logPath = "logs/agent.log"
	}

	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}

	file, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %w", err)
	}

	agentLogger = &AgentLogger{
		file:    file,
		logPath: logPath,
		entries: make([]LogEntry, 0, maxSize),
		maxSize: maxSize,
		enabled: true,
	}

	return nil
}

func GetAgentLogger() *AgentLogger {
	return agentLogger
}

func (l *AgentLogger) Log(level LogLevel, category string, message string, data map[string]interface{}) {
	if l == nil || !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Level:     level,
		Category:  category,
		Message:   message,
		Data:      data,
	}

	l.mu.Lock()
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.maxSize {
		l.entries = l.entries[len(l.entries)-l.maxSize:]
	}
	l.mu.Unlock()

	l.writeToFile(entry)
}

func (l *AgentLogger) LogWithRequestID(level LogLevel, category string, message string, requestID string, data map[string]interface{}) {
	if l == nil || !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Level:     level,
		Category:  category,
		Message:   message,
		RequestID: requestID,
		Data:      data,
	}

	l.mu.Lock()
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.maxSize {
		l.entries = l.entries[len(l.entries)-l.maxSize:]
	}
	l.mu.Unlock()

	l.writeToFile(entry)
}

func (l *AgentLogger) LogWithDuration(level LogLevel, category string, message string, durationMs int64, data map[string]interface{}) {
	if l == nil || !l.enabled {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now().Format("2006-01-02 15:04:05.000"),
		Level:     level,
		Category:  category,
		Message:   message,
		Duration:  durationMs,
		Data:      data,
	}

	l.mu.Lock()
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.maxSize {
		l.entries = l.entries[len(l.entries)-l.maxSize:]
	}
	l.mu.Unlock()

	l.writeToFile(entry)
}

func (l *AgentLogger) writeToFile(entry LogEntry) {
	if l.file == nil {
		return
	}

	jsonData, _ := json.Marshal(entry)
	l.file.WriteString(string(jsonData) + "\n")
}

func (l *AgentLogger) GetEntries(limit int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if limit <= 0 || limit > len(l.entries) {
		limit = len(l.entries)
	}

	if limit > 100 {
		limit = 100
	}

	start := len(l.entries) - limit
	if start < 0 {
		start = 0
	}

	result := make([]LogEntry, limit)
	copy(result, l.entries[start:])
	return result
}

func (l *AgentLogger) GetEntriesByCategory(category string, limit int) []LogEntry {
	l.mu.RLock()
	defer l.mu.RUnlock()

	var result []LogEntry
	for i := len(l.entries) - 1; i >= 0 && len(result) < limit; i-- {
		if l.entries[i].Category == category {
			result = append(result, l.entries[i])
		}
	}
	return result
}

func (l *AgentLogger) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = make([]LogEntry, 0, l.maxSize)
}

func (l *AgentLogger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}

func LogUserInput(message string, requestID string) {
	if agentLogger != nil {
		agentLogger.LogWithRequestID(LogLevelInfo, "USER_INPUT", "用户输入", requestID, map[string]interface{}{
			"message": message,
		})
	}
}

func LogLLMRequest(messages []ChatMessage, requestID string) {
	if agentLogger != nil {
		msgData := make([]map[string]interface{}, 0, len(messages))
		for _, m := range messages {
			msgData = append(msgData, map[string]interface{}{
				"role":    m.Role,
				"content": m.Content,
			})
		}
		agentLogger.LogWithRequestID(LogLevelInfo, "LLM_REQUEST", "发送LLM请求", requestID, map[string]interface{}{
			"messages": msgData,
		})
	}
}

func LogLLMResponse(response *ChatResponse, requestID string, durationMs int64) {
	if agentLogger != nil {
		data := map[string]interface{}{
			"model":          response.Model,
			"finish_reason":  "",
			"content":        "",
			"tool_calls":     nil,
			"prompt_tokens":  response.Usage.PromptTokens,
			"completion_tokens": response.Usage.CompletionTokens,
		}

		if len(response.Choices) > 0 {
			data["finish_reason"] = response.Choices[0].FinishReason
			data["content"] = response.Choices[0].Message.Content
			if len(response.Choices[0].Message.ToolCalls) > 0 {
				tools := make([]map[string]interface{}, 0)
				for _, tc := range response.Choices[0].Message.ToolCalls {
					tools = append(tools, map[string]interface{}{
						"id":        tc.ID,
						"type":      tc.Type,
						"function":  tc.Function.Name,
						"arguments": tc.Function.Arguments,
					})
				}
				data["tool_calls"] = tools
			}
		}

		agentLogger.LogWithDuration(LogLevelInfo, "LLM_RESPONSE", "LLM响应", durationMs, data)
	}
}

func LogToolExecution(toolName string, input string, output string, durationMs int64, err error) {
	if agentLogger != nil {
		level := LogLevelInfo
		data := map[string]interface{}{
			"tool":   toolName,
			"input":  input,
			"output": output,
		}
		if err != nil {
			level = LogLevelError
			data["error"] = err.Error()
		}
		agentLogger.LogWithDuration(level, "TOOL_EXEC", "工具执行", durationMs, data)
	}
}

func LogSandboxAction(action string, sandboxID string, details map[string]interface{}) {
	if agentLogger != nil {
		if details == nil {
			details = make(map[string]interface{})
		}
		details["sandbox_id"] = sandboxID
		agentLogger.Log(LogLevelInfo, "SANDBOX", action, details)
	}
}

func LogFinalResponse(response string, requestID string, durationMs int64) {
	if agentLogger != nil {
		agentLogger.LogWithDuration(LogLevelInfo, "FINAL_RESPONSE", "最终响应", durationMs, map[string]interface{}{
			"response":   response,
			"request_id": requestID,
		})
	}
}
