"""OpenAI 兼容 API 客户端实现。

支持 OpenAI、DeepSeek、阿里云 DashScope 等兼容接口。
"""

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
class OpenAIConfig:
    """OpenAI API 配置。"""

    api_key: str
    base_url: str | None = None
    organization: str | None = None
    model: str | None = None

    @classmethod
    def from_env(cls) -> "OpenAIConfig":
        """从环境变量创建配置。"""
        import os
        return cls(
            api_key=os.environ.get("MIXCLAW_API_KEY", os.environ.get("OPENAI_API_KEY", "")),
            base_url=os.environ.get("MIXCLAW_API_BASE", os.environ.get("OPENAI_BASE_URL")),
            model=os.environ.get("MIXCLAW_MODEL"),
        )

    @classmethod
    def from_config(cls, config: "LLMConfig | None" = None) -> "OpenAIConfig":
        """从 LLMConfig 创建配置。"""
        if config is None:
            from mixclaw.coreEngine.config import get_config
            config = get_config()
        return cls(
            api_key=config.api_key,
            base_url=config.api_base,
            model=config.model,
        )


class OpenAIClient:
    """OpenAI 兼容 API 客户端。

    支持:
    - OpenAI
    - DeepSeek
    - 阿里云 DashScope
    - 其他 OpenAI 兼容接口
    """

    def __init__(self, config: OpenAIConfig | None = None) -> None:
        if config is None:
            config = OpenAIConfig.from_env()
        self._config = config
        self._client = self._create_client()
        log.info(f"OpenAI 客户端已初始化: base_url={config.base_url}, model={config.model}")

    def _create_client(self) -> Any:
        try:
            from openai import AsyncOpenAI
        except ImportError:
            raise ImportError("请安装 openai: pip install openai")

        kwargs: dict[str, Any] = {"api_key": self._config.api_key}
        if self._config.base_url:
            kwargs["base_url"] = self._config.base_url
        if self._config.organization:
            kwargs["organization"] = self._config.organization

        return AsyncOpenAI(**kwargs)

    @property
    def default_model(self) -> str:
        """默认模型。"""
        return self._config.model or "gpt-4o-mini"

    async def stream_message(
        self, request: ApiMessageRequest
    ) -> AsyncIterator[ApiStreamEvent]:
        model = request.model or self.default_model
        messages = self._build_messages(request)

        params: dict[str, Any] = {
            "model": model,
            "messages": messages,
            "max_tokens": request.max_tokens,
            "stream": True,
            "stream_options": {"include_usage": True},
        }

        if request.tools:
            params["tools"] = self._build_tools(request.tools)

        if request.system_prompt:
            params["messages"].insert(0, {
                "role": "system",
                "content": request.system_prompt,
            })

        log.debug(f"API 请求: model={model}, messages={len(messages)}")

        try:
            stream = await self._client.chat.completions.create(**params)

            text_buffer: list[str] = []
            tool_calls: dict[int, dict[str, Any]] = {}
            usage = UsageSnapshot()

            async for chunk in stream:
                if not chunk.choices:
                    if hasattr(chunk, "usage") and chunk.usage:
                        usage = UsageSnapshot(
                            input_tokens=chunk.usage.prompt_tokens or 0,
                            output_tokens=chunk.usage.completion_tokens or 0,
                        )
                    continue

                delta = chunk.choices[0].delta

                if delta:
                    if delta.content:
                        text_buffer.append(delta.content)
                        yield ApiTextDeltaEvent(text=delta.content)

                    if delta.tool_calls:
                        for tc in delta.tool_calls:
                            idx = tc.index
                            if idx not in tool_calls:
                                tool_calls[idx] = {
                                    "id": tc.id or "",
                                    "type": "function",
                                    "function": {"name": "", "arguments": ""},
                                }
                            if tc.function:
                                if tc.function.name:
                                    tool_calls[idx]["function"]["name"] = tc.function.name
                                if tc.function.arguments:
                                    tool_calls[idx]["function"]["arguments"] += tc.function.arguments

                if hasattr(chunk, "usage") and chunk.usage:
                    usage = UsageSnapshot(
                        input_tokens=chunk.usage.prompt_tokens or 0,
                        output_tokens=chunk.usage.completion_tokens or 0,
                    )

            content: list[TextBlock | ToolUseBlock] = []
            if text_buffer:
                content.append(TextBlock(text="".join(text_buffer)))

            for tc in sorted(tool_calls.keys()):
                tool_data = tool_calls[tc]
                try:
                    args = json.loads(tool_data["function"]["arguments"] or "{}")
                except json.JSONDecodeError:
                    args = {}
                content.append(ToolUseBlock(
                    id=tool_data["id"],
                    name=tool_data["function"]["name"],
                    input=args,
                ))

            message = ConversationMessage(role="assistant", content=content)

            log.debug(f"API 响应: tokens={usage.total_tokens}")

            yield ApiMessageCompleteEvent(
                message=message,
                usage=usage,
                stop_reason="end_turn",
            )

        except Exception as e:
            log.error(f"API 错误: {e}")
            raise

    def _build_messages(self, request: ApiMessageRequest) -> list[dict[str, Any]]:
        messages = []
        for msg in request.messages:
            api_msg: dict[str, Any] = {"role": msg.role}

            if msg.role == "user":
                if len(msg.content) == 1:
                    block = msg.content[0]
                    if isinstance(block, TextBlock):
                        api_msg["content"] = block.text
                    elif hasattr(block, "tool_use_id"):
                        api_msg["content"] = getattr(block, "content", "")
                        api_msg["tool_call_id"] = getattr(block, "tool_use_id", "")
                    else:
                        api_msg["content"] = [serialize_content_block(block)]
                else:
                    api_msg["content"] = [serialize_content_block(b) for b in msg.content]

            elif msg.role == "assistant":
                content_list = []
                for block in msg.content:
                    if isinstance(block, TextBlock):
                        content_list.append({"type": "text", "text": block.text})
                if content_list:
                    api_msg["content"] = content_list

                if msg.tool_uses:
                    api_msg["tool_calls"] = [
                        {
                            "id": tc.id,
                            "type": "function",
                            "function": {
                                "name": tc.name,
                                "arguments": json.dumps(tc.input),
                            },
                        }
                        for tc in msg.tool_uses
                    ]

            messages.append(api_msg)
        return messages

    def _build_tools(self, tools: list[dict[str, Any]]) -> list[dict[str, Any]]:
        result = []
        for tool in tools:
            if tool.get("type") == "function":
                result.append(tool)
            else:
                result.append({
                    "type": "function",
                    "function": {
                        "name": tool.get("name", ""),
                        "description": tool.get("description", ""),
                        "parameters": tool.get("input_schema", tool.get("parameters", {})),
                    },
                })
        return result


def serialize_content_block(block: Any) -> dict[str, Any]:
    """序列化内容块。"""
    if isinstance(block, TextBlock):
        return {"type": "text", "text": block.text}
    if isinstance(block, ToolUseBlock):
        return {
            "type": "tool_use",
            "id": block.id,
            "name": block.name,
            "input": block.input,
        }
    return {"type": "text", "text": str(block)}
