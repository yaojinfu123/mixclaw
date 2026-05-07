"""真实 LLM 连接示例。

使用前请设置环境变量:
- OPENAI_API_KEY 或
- ANTHROPIC_API_KEY
"""

import asyncio
import os
from mixclaw.coreEngine import (
    QueryEngine,
    OpenAIClient,
    OpenAIConfig,
    AnthropicClient,
    AnthropicConfig,
    AssistantTextDelta,
    AssistantTurnComplete,
    ToolExecutionStarted,
    ToolExecutionCompleted,
)


async def test_openai():
    """测试 OpenAI 连接。"""
    api_key = os.environ.get("OPENAI_API_KEY")
    if not api_key:
        print("请设置 OPENAI_API_KEY 环境变量")
        return

    print("=" * 50)
    print("测试 OpenAI GPT-4")
    print("=" * 50)

    client = OpenAIClient(OpenAIConfig(api_key=api_key))
    engine = QueryEngine(
        api_client=client,
        cwd=".",
        model="gpt-4o-mini",
        system_prompt="你是一个友好的助手，用中文回答。",
        max_turns=1,
    )

    print("用户: 你好，请简单介绍一下你自己。")
    print("助手: ", end="", flush=True)

    async for event in engine.submit_message("你好，请简单介绍一下你自己。"):
        if isinstance(event, AssistantTextDelta):
            print(event.text, end="", flush=True)
        elif isinstance(event, AssistantTurnComplete):
            print(f"\n[Tokens: {event.usage.total_tokens}]")

    print()


async def test_anthropic():
    """测试 Anthropic 连接。"""
    api_key = os.environ.get("ANTHROPIC_API_KEY")
    if not api_key:
        print("请设置 ANTHROPIC_API_KEY 环境变量")
        return

    print("=" * 50)
    print("测试 Anthropic Claude")
    print("=" * 50)

    client = AnthropicClient(AnthropicConfig(api_key=api_key))
    engine = QueryEngine(
        api_client=client,
        cwd=".",
        model="claude-3-haiku-20240307",
        system_prompt="你是一个友好的助手，用中文回答。",
        max_turns=1,
    )

    print("用户: 你好，请简单介绍一下你自己。")
    print("助手: ", end="", flush=True)

    async for event in engine.submit_message("你好，请简单介绍一下你自己。"):
        if isinstance(event, AssistantTextDelta):
            print(event.text, end="", flush=True)
        elif isinstance(event, AssistantTurnComplete):
            print(f"\n[Tokens: {event.usage.total_tokens}]")

    print()


async def test_openai_with_tools():
    """测试 OpenAI 工具调用。"""
    api_key = os.environ.get("OPENAI_API_KEY")
    if not api_key:
        print("请设置 OPENAI_API_KEY 环境变量")
        return

    print("=" * 50)
    print("测试 OpenAI 工具调用")
    print("=" * 50)

    async def weather_tool(name: str, args: dict) -> str:
        city = args.get("city", "未知")
        return f"{city} 今天天气: 晴天，25°C"

    tools = [
        {
            "type": "function",
            "function": {
                "name": "get_weather",
                "description": "获取指定城市的天气",
                "parameters": {
                    "type": "object",
                    "properties": {
                        "city": {
                            "type": "string",
                            "description": "城市名称",
                        }
                    },
                    "required": ["city"],
                },
            },
        }
    ]

    client = OpenAIClient(OpenAIConfig(api_key=api_key))
    engine = QueryEngine(
        api_client=client,
        cwd=".",
        model="gpt-4o-mini",
        system_prompt="你是一个有帮助的助手，可以使用工具获取信息。",
        tools=tools,
        tool_executor=weather_tool,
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
            print(f"[完成] Tokens: {event.usage.total_tokens}")


async def main():
    print("\n选择测试:")
    print("1. OpenAI")
    print("2. Anthropic")
    print("3. OpenAI + 工具调用")
    print("4. 全部测试")

    choice = input("请输入选项 (1-4): ").strip()

    if choice == "1":
        await test_openai()
    elif choice == "2":
        await test_anthropic()
    elif choice == "3":
        await test_openai_with_tools()
    elif choice == "4":
        await test_openai()
        await test_anthropic()
        await test_openai_with_tools()
    else:
        print("无效选项")


if __name__ == "__main__":
    asyncio.run(main())
