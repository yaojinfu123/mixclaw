"""CoreEngine - 核心引擎模块。

提供 Agent Loop 的核心实现：
- 消息模型
- 流式事件
- 查询引擎
- API 客户端
- 配置管理
"""

from mixclaw.coreEngine.config import (
    LLMConfig,
    load_env,
    get_config,
    init_config,
)
from mixclaw.coreEngine.messages import (
    ConversationMessage,
    TextBlock,
    ImageBlock,
    ToolUseBlock,
    ToolResultBlock,
)
from mixclaw.coreEngine.stream_events import (
    AssistantTextDelta,
    AssistantTurnComplete,
    ToolExecutionStarted,
    ToolExecutionCompleted,
    ErrorEvent,
    StatusEvent,
    StreamEvent,
)
from mixclaw.coreEngine.usage import UsageSnapshot, CostTracker
from mixclaw.coreEngine.client import (
    ApiMessageRequest,
    ApiStreamEvent,
    SupportsStreamingMessages,
    MockApiClient,
)
from mixclaw.coreEngine.openai_client import OpenAIClient, OpenAIConfig
from mixclaw.coreEngine.anthropic_client import AnthropicClient, AnthropicConfig
from mixclaw.coreEngine.query import QueryContext, run_query, MaxTurnsExceeded
from mixclaw.coreEngine.query_engine import QueryEngine

__all__ = [
    "LLMConfig",
    "load_env",
    "get_config",
    "init_config",
    "ConversationMessage",
    "TextBlock",
    "ImageBlock",
    "ToolUseBlock",
    "ToolResultBlock",
    "AssistantTextDelta",
    "AssistantTurnComplete",
    "ToolExecutionStarted",
    "ToolExecutionCompleted",
    "ErrorEvent",
    "StatusEvent",
    "StreamEvent",
    "UsageSnapshot",
    "CostTracker",
    "ApiMessageRequest",
    "ApiStreamEvent",
    "SupportsStreamingMessages",
    "MockApiClient",
    "OpenAIClient",
    "OpenAIConfig",
    "AnthropicClient",
    "AnthropicConfig",
    "QueryContext",
    "run_query",
    "MaxTurnsExceeded",
    "QueryEngine",
]
