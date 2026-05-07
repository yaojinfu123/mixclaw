package sandbox

import (
	"github.com/mixclaw/sandbox/pkg/config"
)

// AgentAdapter Agent 适配器，用于与 LLM Agent 服务集成。
//
// 职责：
//   - 提供 Function Calling 工具定义
//   - 作为 Agent 服务与 Sandbox 服务的桥梁
//
// 并发安全：此结构体不保存请求相关的状态，可安全并发使用。
type AgentAdapter struct {
	cfg  *config.Config // 全局配置
	pool *ContainerPool // 容器池管理器
}

// NewAgentAdapter 创建 Agent 适配器实例。
//
// 参数说明：
//   - cfg: 全局配置
//   - pool: 容器池管理器
//
// 返回值：Agent 适配器实例。
func NewAgentAdapter(cfg *config.Config, pool *ContainerPool) *AgentAdapter {
	return &AgentAdapter{
		cfg:  cfg,
		pool: pool,
	}
}

// GetFunctionCallingTools 获取 Function Calling 工具列表。
//
// 返回值：工具列表（OpenAI Function Calling 格式）。
//
// 用途：供 LLM Agent 发现可用的工具。
//
// 注意：当前实现返回空列表，待后续扩展。
func (a *AgentAdapter) GetFunctionCallingTools() []interface{} {
	return []interface{}{}
}

// AgentService Agent 服务接口（预留）。
//
// 用途：定义 Agent 服务的基本能力，如对话、工具调用等。
type AgentService struct{}

// Chat 处理对话请求。
//
// 参数说明：
//   - ctx: 上下文
//   - message: 用户消息
//
// 返回值：Agent 响应。
//
// 注意：当前实现为占位符，返回 nil。
func (a *AgentService) Chat(ctx interface{}, message string) interface{} {
	return nil
}
