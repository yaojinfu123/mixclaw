"""对话消息模型。

定义 Agent Loop 使用的对话消息结构。
"""

from __future__ import annotations

import base64
import mimetypes
from pathlib import Path
from typing import Any, Annotated, Literal
from uuid import uuid4

from pydantic import BaseModel, Field, field_validator


class TextBlock(BaseModel):
    """纯文本内容块。"""

    type: Literal["text"] = "text"
    text: str


class ImageBlock(BaseModel):
    """图像内容块。"""

    type: Literal["image"] = "image"
    media_type: str
    data: str
    source_path: str | None = None

    @classmethod
    def from_path(cls, path: str | Path) -> "ImageBlock":
        resolved = Path(path).expanduser().resolve()
        media_type, _ = mimetypes.guess_type(str(resolved))
        if not media_type or not media_type.startswith("image/"):
            raise ValueError(f"Unsupported image: {resolved}")
        payload = base64.b64encode(resolved.read_bytes()).decode("ascii")
        return cls(media_type=media_type, data=payload, source_path=str(resolved))


class ToolUseBlock(BaseModel):
    """工具调用请求块。"""

    type: Literal["tool_use"] = "tool_use"
    id: str = Field(default_factory=lambda: f"toolu_{uuid4().hex[:24]}")
    name: str
    input: dict[str, Any] = Field(default_factory=dict)


class ToolResultBlock(BaseModel):
    """工具执行结果块。"""

    type: Literal["tool_result"] = "tool_result"
    tool_use_id: str
    content: str
    is_error: bool = False


ContentBlock = Annotated[
    TextBlock | ImageBlock | ToolUseBlock | ToolResultBlock,
    Field(discriminator="type"),
]


class ConversationMessage(BaseModel):
    """对话消息。"""

    role: Literal["user", "assistant"]
    content: list[ContentBlock] = Field(default_factory=list)

    @field_validator("content", mode="before")
    @classmethod
    def _normalize_content(cls, value: Any) -> list[Any]:
        if value is None:
            return []
        return value

    @classmethod
    def from_user_text(cls, text: str) -> "ConversationMessage":
        return cls(role="user", content=[TextBlock(text=text)])

    @classmethod
    def from_assistant_text(cls, text: str) -> "ConversationMessage":
        return cls(role="assistant", content=[TextBlock(text=text)])

    @property
    def text(self) -> str:
        return "".join(
            block.text for block in self.content if isinstance(block, TextBlock)
        )

    @property
    def tool_uses(self) -> list[ToolUseBlock]:
        return [block for block in self.content if isinstance(block, ToolUseBlock)]

    def to_api_param(self) -> dict[str, Any]:
        return {
            "role": self.role,
            "content": [serialize_content_block(block) for block in self.content],
        }


def serialize_content_block(block: ContentBlock) -> dict[str, Any]:
    if isinstance(block, TextBlock):
        return {"type": "text", "text": block.text}
    if isinstance(block, ImageBlock):
        return {
            "type": "image",
            "source": {
                "type": "base64",
                "media_type": block.media_type,
                "data": block.data,
            },
        }
    if isinstance(block, ToolUseBlock):
        return {
            "type": "tool_use",
            "id": block.id,
            "name": block.name,
            "input": block.input,
        }
    return {
        "type": "tool_result",
        "tool_use_id": block.tool_use_id,
        "content": block.content,
        "is_error": block.is_error,
    }


def sanitize_conversation_messages(
    messages: list[ConversationMessage],
) -> list[ConversationMessage]:
    sanitized: list[ConversationMessage] = []
    pending_tool_use_ids: set[str] = set()

    for message in messages:
        if message.role == "assistant" and not message.content:
            continue

        tool_results = [
            block
            for block in message.content
            if isinstance(block, ToolResultBlock)
        ] if message.role == "user" else []

        if pending_tool_use_ids and message.role == "user" and tool_results:
            result_ids = {block.tool_use_id for block in tool_results}
            if pending_tool_use_ids.issubset(result_ids):
                pending_tool_use_ids = set()

        if message.role == "assistant":
            tool_uses = message.tool_uses
            if tool_uses:
                pending_tool_use_ids = {block.id for block in tool_uses}

        sanitized.append(message)

    return sanitized
