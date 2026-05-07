"""流式事件定义。

定义 Agent Loop 产生的流式事件类型。
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Any, Literal

from mixclaw.coreEngine.messages import ConversationMessage
from mixclaw.coreEngine.usage import UsageSnapshot


@dataclass(frozen=True)
class AssistantTextDelta:
    """增量助手文本事件。"""

    text: str


@dataclass(frozen=True)
class AssistantTurnComplete:
    """助手轮次完成事件。"""

    message: ConversationMessage
    usage: UsageSnapshot
    stop_reason: str | None = None


@dataclass(frozen=True)
class ToolExecutionStarted:
    """工具开始执行事件。"""

    tool_name: str
    tool_input: dict[str, Any]


@dataclass(frozen=True)
class ToolExecutionCompleted:
    """工具执行完成事件。"""

    tool_name: str
    output: str
    is_error: bool = False


@dataclass(frozen=True)
class ErrorEvent:
    """错误事件。"""

    message: str
    recoverable: bool = True


@dataclass(frozen=True)
class StatusEvent:
    """状态消息事件。"""

    message: str


StreamEvent = (
    AssistantTextDelta
    | AssistantTurnComplete
    | ToolExecutionStarted
    | ToolExecutionCompleted
    | ErrorEvent
    | StatusEvent
)
