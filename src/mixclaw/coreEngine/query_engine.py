"""查询引擎 - 对话管理器。

持有对话历史并驱动查询循环的入口。
"""

from __future__ import annotations

from pathlib import Path
from typing import AsyncIterator, Callable, Awaitable, Any

from mixclaw.coreEngine.client import SupportsStreamingMessages
from mixclaw.coreEngine.messages import ConversationMessage
from mixclaw.coreEngine.query import (
    QueryContext,
    run_query,
    MaxTurnsExceeded,
    PermissionPrompt,
    AskUserPrompt,
)
from mixclaw.coreEngine.stream_events import AssistantTurnComplete, StreamEvent
from mixclaw.coreEngine.usage import CostTracker


class QueryEngine:
    """对话引擎 - 持有对话历史并驱动查询循环。

    主要职责:
    1. 管理对话历史 (_messages)
    2. 调用 run_query() 执行查询循环
    3. 追踪费用和使用量
    """

    def __init__(
        self,
        *,
        api_client: SupportsStreamingMessages,
        cwd: str | Path,
        model: str,
        system_prompt: str = "You are a helpful assistant.",
        max_tokens: int = 4096,
        max_turns: int | None = 8,
        tools: list[dict[str, Any]] | None = None,
        tool_executor: Callable[[str, dict[str, Any]], Awaitable[str]] | None = None,
        permission_prompt: PermissionPrompt | None = None,
    ) -> None:
        self._api_client = api_client
        self._cwd = Path(cwd).resolve()
        self._model = model
        self._system_prompt = system_prompt
        self._max_tokens = max_tokens
        self._max_turns = max_turns
        self._tools = tools
        self._tool_executor = tool_executor
        self._permission_prompt = permission_prompt
        self._messages: list[ConversationMessage] = []
        self._cost_tracker = CostTracker()

    @property
    def messages(self) -> list[ConversationMessage]:
        return list(self._messages)

    @property
    def model(self) -> str:
        return self._model

    @property
    def system_prompt(self) -> str:
        return self._system_prompt

    @property
    def total_usage(self) -> "UsageSnapshot":
        return self._cost_tracker.total

    def clear(self) -> None:
        self._messages.clear()
        self._cost_tracker.reset()

    def set_system_prompt(self, prompt: str) -> None:
        self._system_prompt = prompt

    def set_model(self, model: str) -> None:
        self._model = model

    def set_max_turns(self, max_turns: int | None) -> None:
        self._max_turns = None if max_turns is None else max(1, int(max_turns))

    def load_messages(self, messages: list[ConversationMessage]) -> None:
        self._messages = list(messages)

    async def submit_message(
        self, prompt: str | ConversationMessage
    ) -> AsyncIterator[StreamEvent]:
        """提交用户消息 - 执行查询循环的入口。

        Args:
            prompt: 用户输入的提示或消息对象

        Returns:
            AsyncIterator[StreamEvent]: 流式事件迭代器
        """
        user_message = (
            prompt
            if isinstance(prompt, ConversationMessage)
            else ConversationMessage.from_user_text(prompt)
        )

        self._messages.append(user_message)

        context = QueryContext(
            api_client=self._api_client,
            cwd=self._cwd,
            model=self._model,
            system_prompt=self._system_prompt,
            max_tokens=self._max_tokens,
            max_turns=self._max_turns,
            tools=self._tools,
            tool_executor=self._tool_executor,
            permission_prompt=self._permission_prompt,
        )

        query_messages = list(self._messages)

        try:
            async for event, usage in run_query(context, query_messages):
                if usage is not None:
                    self._cost_tracker.add(usage)
                yield event
            self._messages = query_messages
        except MaxTurnsExceeded as e:
            from mixclaw.coreEngine.stream_events import ErrorEvent
            yield ErrorEvent(
                message=f"Stopped after {e.max_turns} turns (max_turns).",
                recoverable=False,
            )

    async def continue_pending(
        self, *, max_turns: int | None = None
    ) -> AsyncIterator[StreamEvent]:
        """继续中断的工具循环。"""
        context = QueryContext(
            api_client=self._api_client,
            cwd=self._cwd,
            model=self._model,
            system_prompt=self._system_prompt,
            max_tokens=self._max_tokens,
            max_turns=max_turns if max_turns is not None else self._max_turns,
            tools=self._tools,
            tool_executor=self._tool_executor,
            permission_prompt=self._permission_prompt,
        )

        async for event, usage in run_query(context, self._messages):
            if usage is not None:
                self._cost_tracker.add(usage)
            yield event
