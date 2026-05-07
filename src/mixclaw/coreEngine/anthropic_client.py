"""Anthropic API 客户端实现。"""

from __future__ import annotations

import json
import logging
from dataclasses import dataclass
from typing import Any, AsyncIterator

from mixclaw.coreEngine.client import (
    ApiMessageRequest,
    ApiStreamEvent,
    ApiTextDeltaEvent,
    ApiMessageCompleteEvent,
    ApiRetryEvent,
    SupportsStreamingMessages,
)
from mixclaw.coreEngine.messages import (
    ConversationMessage,
    TextBlock,
    ToolUseBlock,
)
from mixclaw.coreEngine.usage import UsageSnapshot

log = logging.getLogger(__name__)


@dataclass
class AnthropicConfig:
    """Anthropic API 配置。"""

    api_key: str
    base_url: str | None = None


class AnthropicClient:
    """Anthropic API 客户端。"""

    def __init__(self, config: AnthropicConfig) -> None:
        self._config = config
        self._client = self._create_client()

    def _create_client(self) -> Any:
        try:
            from anthropic import AsyncAnthropic
        except ImportError:
            raise ImportError(
                "请安装 anthropic: pip install anthropic"
            )

        kwargs: dict[str, Any] = {"api_key": self._config.api_key}
        if self._config.base_url:
            kwargs["base_url"] = self._config.base_url

        return AsyncAnthropic(**kwargs)

    async def stream_message(
        self, request: ApiMessageRequest
    ) -> AsyncIterator[ApiStreamEvent]:
        messages = self._build_messages(request)

        params: dict[str, Any] = {
            "model": request.model,
            "messages": messages,
            "max_tokens": request.max_tokens,
        }

        if request.system_prompt:
            params["system"] = request.system_prompt

        if request.tools:
            params["tools"] = self._build_tools(request.tools)

        try:
            async with self._client.messages.stream(**params) as stream:
                text_buffer: list[str] = []
                tool_uses: list[ToolUseBlock] = []

                async for event in stream:
                    if event.type == "content_block_delta":
                        if hasattr(event.delta, "text"):
                            text_buffer.append(event.delta.text)
                            yield ApiTextDeltaEvent(text=event.delta.text)

                    elif event.type == "content_block_start":
                        block = event.content_block
                        if hasattr(block, "type") and block.type == "tool_use":
                            tool_uses.append(ToolUseBlock(
                                id=block.id,
                                name=block.name,
                                input={},
                            ))

                    elif event.type == "content_block_delta":
                        if hasattr(event.delta, "partial_json"):
                            for tu in tool_uses:
                                if event.index < len(tool_uses):
                                    try:
                                        tool_uses[event.index].input = json.loads(
                                            event.delta.partial_json or "{}"
                                        )
                                    except json.JSONDecodeError:
                                        pass

                final_message = await stream.get_final_message()

                content: list[TextBlock | ToolUseBlock] = []
                if text_buffer:
                    content.append(TextBlock(text="".join(text_buffer)))
                content.extend(tool_uses)

                message = ConversationMessage(role="assistant", content=content)

                usage = UsageSnapshot(
                    input_tokens=final_message.usage.input_tokens,
                    output_tokens=final_message.usage.output_tokens,
                )

                yield ApiMessageCompleteEvent(
                    message=message,
                    usage=usage,
                    stop_reason=final_message.stop_reason,
                )

        except Exception as e:
            log.error("Anthropic API error: %s", e)
            raise

    def _build_messages(self, request: ApiMessageRequest) -> list[dict[str, Any]]:
        messages = []
        for msg in request.messages:
            messages.append(msg.to_api_param())
        return messages

    def _build_tools(self, tools: list[dict[str, Any]]) -> list[dict[str, Any]]:
        result = []
        for tool in tools:
            result.append({
                "name": tool.get("name", ""),
                "description": tool.get("description", ""),
                "input_schema": tool.get("input_schema", {}),
            })
        return result
