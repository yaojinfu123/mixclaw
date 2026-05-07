"""核心查询循环。

驱动 Agent Loop 的完整生命周期：
用户输入 → API 调用 → 工具执行 → 循环
"""

from __future__ import annotations

import logging
from dataclasses import dataclass
from pathlib import Path
from typing import Any, AsyncIterator, Callable, Awaitable

from mixclaw.coreEngine.client import (
    ApiMessageRequest,
    ApiStreamEvent,
    ApiTextDeltaEvent,
    ApiMessageCompleteEvent,
    SupportsStreamingMessages,
)
from mixclaw.coreEngine.messages import (
    ConversationMessage,
    TextBlock,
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
from mixclaw.coreEngine.usage import UsageSnapshot

log = logging.getLogger(__name__)

PermissionPrompt = Callable[[str, str], Awaitable[bool]]
AskUserPrompt = Callable[[str], Awaitable[str]]


class MaxTurnsExceeded(RuntimeError):
    """超过最大轮次限制。"""

    def __init__(self, max_turns: int) -> None:
        super().__init__(f"Exceeded maximum turn limit ({max_turns})")
        self.max_turns = max_turns


@dataclass
class QueryContext:
    """查询上下文，在一次查询运行中共享的所有状态。"""

    api_client: SupportsStreamingMessages
    cwd: Path
    model: str
    system_prompt: str
    max_tokens: int = 4096
    max_turns: int | None = 8
    tools: list[dict[str, Any]] | None = None
    tool_executor: Callable[[str, dict[str, Any]], Awaitable[str]] | None = None
    permission_prompt: PermissionPrompt | None = None


async def run_query(
    context: QueryContext,
    messages: list[ConversationMessage],
) -> AsyncIterator[tuple[StreamEvent, UsageSnapshot | None]]:
    """核心查询循环 - 持续运行直到模型不再请求工具。

    流程:
    1. 调用 API 获取响应
    2. 解析响应内容 (文本 + 工具调用)
    3. 如果有工具调用 → 执行工具
    4. 如果无工具调用 → 返回结果，循环结束

    注意: messages 列表会被直接修改，添加 assistant 和 tool result 消息。
    """
    turn_count = 0

    while True:
        if context.max_turns is not None and turn_count >= context.max_turns:
            raise MaxTurnsExceeded(context.max_turns)

        turn_count += 1
        log.debug("Agent loop turn %d", turn_count)

        yield StatusEvent(message=f"Thinking... (turn {turn_count})"), None

        request = ApiMessageRequest(
            model=context.model,
            messages=messages,
            system_prompt=context.system_prompt,
            max_tokens=context.max_tokens,
            tools=context.tools or [],
        )

        assistant_message: ConversationMessage | None = None
        usage_snapshot: UsageSnapshot | None = None
        text_buffer: list[str] = []

        async for event in context.api_client.stream_message(request):
            if isinstance(event, ApiTextDeltaEvent):
                text_buffer.append(event.text)
                yield AssistantTextDelta(text=event.text), None
            elif isinstance(event, ApiMessageCompleteEvent):
                assistant_message = event.message
                usage_snapshot = event.usage

        if assistant_message is None:
            yield ErrorEvent(message="No response from API", recoverable=True), None
            return

        messages.append(assistant_message)

        tool_uses = assistant_message.tool_uses
        if not tool_uses:
            yield AssistantTurnComplete(
                message=assistant_message,
                usage=usage_snapshot or UsageSnapshot(),
            ), usage_snapshot
            return

        tool_results: list[ToolResultBlock] = []
        for tool_use in tool_uses:
            yield ToolExecutionStarted(
                tool_name=tool_use.name,
                tool_input=tool_use.input,
            ), None

            try:
                if context.tool_executor is None:
                    result = f"Tool '{tool_use.name}' not implemented"
                    is_error = True
                else:
                    result = await context.tool_executor(tool_use.name, tool_use.input)
                    is_error = False
            except Exception as e:
                result = f"Tool execution error: {e}"
                is_error = True

            yield ToolExecutionCompleted(
                tool_name=tool_use.name,
                output=result,
                is_error=is_error,
            ), None

            tool_results.append(ToolResultBlock(
                tool_use_id=tool_use.id,
                content=result,
                is_error=is_error,
            ))

        user_message = ConversationMessage(role="user", content=tool_results)
        messages.append(user_message)
