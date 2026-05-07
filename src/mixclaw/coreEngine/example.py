"""Agent Loop 使用示例。

演示如何使用 CoreEngine 创建一个简单的 Agent 对话。
"""

import asyncio
from mixclaw.coreEngine import (
    QueryEngine,
    MockApiClient,
    ConversationMessage,
    AssistantTextDelta,
    AssistantTurnComplete,
    ToolExecutionStarted,
    ToolExecutionCompleted,
)


async def simple_chat():
    """简单对话示例。"""
    engine = QueryEngine(
        api_client=MockApiClient(response="你好！我是 MixClaw Agent，有什么可以帮助你的吗？"),
        cwd=".",
        model="mock-model",
        system_prompt="你是一个友好的助手。",
        max_turns=1,
    )

    print("用户: 你好！")
    print("助手: ", end="", flush=True)

    async for event in engine.submit_message("你好！"):
        if isinstance(event, AssistantTextDelta):
            print(event.text, end="", flush=True)
        elif isinstance(event, AssistantTurnComplete):
            print()
            print(f"[Token 使用: {event.usage.total_tokens}]")

    print()


async def tool_calling_example():
    """工具调用示例。"""

    async def my_tool_executor(name: str, args: dict) -> str:
        if name == "get_weather":
            city = args.get("city", "Unknown")
            return f"{city} 的天气: 晴天，25°C"
        elif name == "calculate":
            expr = args.get("expression", "0")
            try:
                return f"计算结果: {eval(expr)}"
            except Exception as e:
                return f"计算错误: {e}"
        return f"未知工具: {name}"

    tools = [
        {
            "name": "get_weather",
            "description": "获取指定城市的天气",
            "input_schema": {
                "type": "object",
                "properties": {
                    "city": {"type": "string", "description": "城市名称"}
                },
                "required": ["city"],
            },
        },
        {
            "name": "calculate",
            "description": "执行数学计算",
            "input_schema": {
                "type": "object",
                "properties": {
                    "expression": {"type": "string", "description": "数学表达式"}
                },
                "required": ["expression"],
            },
        },
    ]

    engine = QueryEngine(
        api_client=MockApiClient(),
        cwd=".",
        model="mock-model",
        system_prompt="你是一个有帮助的助手，可以使用工具。",
        tools=tools,
        tool_executor=my_tool_executor,
        max_turns=3,
    )

    print("用户: 北京今天天气怎么样？")

    async for event in engine.submit_message("北京今天天气怎么样？"):
        if isinstance(event, AssistantTextDelta):
            print(f"[文本] {event.text}")
        elif isinstance(event, ToolExecutionStarted):
            print(f"[工具调用] {event.tool_name}({event.tool_input})")
        elif isinstance(event, ToolExecutionCompleted):
            print(f"[工具结果] {event.output}")
        elif isinstance(event, AssistantTurnComplete):
            print(f"[完成] {event.message.text}")


async def main():
    print("=" * 50)
    print("示例 1: 简单对话")
    print("=" * 50)
    await simple_chat()

    print("\n" + "=" * 50)
    print("示例 2: 工具调用")
    print("=" * 50)
    await tool_calling_example()


if __name__ == "__main__":
    asyncio.run(main())
