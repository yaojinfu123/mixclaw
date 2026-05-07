"""API 客户端协议定义。

定义与 LLM API 交互的标准接口。
"""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any, AsyncIterator, Protocol

from mixclaw.coreEngine.messages import ConversationMessage
from mixclaw.coreEngine.usage import UsageSnapshot


@dataclass(frozen=True)
class ApiMessageRequest:
    """API 请求参数。"""

    model: str
    messages: list[ConversationMessage]
    system_prompt: str | None = None
    max_tokens: int = 4096
    tools: list[dict[str, Any]] = field(default_factory=list)


@dataclass(frozen=True)
class ApiTextDeltaEvent:
    """增量文本事件。"""

    text: str


@dataclass(frozen=True)
class ApiMessageCompleteEvent:
    """消息完成事件。"""

    message: ConversationMessage
    usage: UsageSnapshot
    stop_reason: str | None = None


@dataclass(frozen=True)
class ApiRetryEvent:
    """重试事件。"""

    message: str
    attempt: int
    max_attempts: int
    delay_seconds: float


ApiStreamEvent = ApiTextDeltaEvent | ApiMessageCompleteEvent | ApiRetryEvent


class SupportsStreamingMessages(Protocol):
    """支持流式消息的 API 客户端协议。"""

    async def stream_message(
        self, request: ApiMessageRequest
    ) -> AsyncIterator[ApiStreamEvent]:
        """流式返回消息事件。"""
        ...


class MockApiClient:
    """模拟 API 客户端，用于测试。"""

    def __init__(self, response: str = "Hello! How can I help you?") -> None:
        self._response = response

    async def stream_message(
        self, request: ApiMessageRequest
    ) -> AsyncIterator[ApiStreamEvent]:
        from mixclaw.coreEngine.messages import ConversationMessage, TextBlock

        yield ApiTextDeltaEvent(text=self._response)
        yield ApiMessageCompleteEvent(
            message=ConversationMessage(
                role="assistant",
                content=[TextBlock(text=self._response)],
            ),
            usage=UsageSnapshot(input_tokens=10, output_tokens=20),
            stop_reason="end_turn",
        )
