"""测试 Agent Loop。"""

import asyncio
from mixclaw.coreEngine import (
    QueryEngine,
    MockApiClient,
    AssistantTextDelta,
    AssistantTurnComplete,
    StatusEvent,
)


async def test_simple_chat():
    """测试简单对话。"""
    print("=" * 50)
    print("测试: 简单对话")
    print("=" * 50)

    engine = QueryEngine(
        api_client=MockApiClient(response="你好！我是 MixClaw Agent。"),
        cwd=".",
        model="mock-model",
        system_prompt="你是一个友好的助手。",
        max_turns=1,
    )

    print("用户: 你好！")
    print("助手: ", end="", flush=True)

    async for event in engine.submit_message("你好！"):
        if isinstance(event, StatusEvent):
            print(f"\n[状态: {event.message}]")
        elif isinstance(event, AssistantTextDelta):
            print(event.text, end="", flush=True)
        elif isinstance(event, AssistantTurnComplete):
            print(f"\n[完成] Token 使用: {event.usage.total_tokens}")

    print("\n测试通过！")


async def test_conversation_history():
    """测试对话历史。"""
    print("\n" + "=" * 50)
    print("测试: 对话历史")
    print("=" * 50)

    engine = QueryEngine(
        api_client=MockApiClient(response="好的，我记住了。"),
        cwd=".",
        model="mock-model",
        max_turns=1,
    )

    async for _ in engine.submit_message("第一句话"):
        pass
    print(f"消息数量: {len(engine.messages)}")

    async for _ in engine.submit_message("第二句话"):
        pass
    print(f"消息数量: {len(engine.messages)}")

    assert len(engine.messages) == 4, f"应该有 4 条消息，实际有 {len(engine.messages)} 条"
    print("测试通过！")


async def test_usage_tracking():
    """测试使用量追踪。"""
    print("\n" + "=" * 50)
    print("测试: 使用量追踪")
    print("=" * 50)

    engine = QueryEngine(
        api_client=MockApiClient(response="测试响应"),
        cwd=".",
        model="mock-model",
        max_turns=1,
    )

    async for _ in engine.submit_message("测试"):
        pass

    usage = engine.total_usage
    print(f"输入 tokens: {usage.input_tokens}")
    print(f"输出 tokens: {usage.output_tokens}")
    print(f"总计 tokens: {usage.total_tokens}")

    assert usage.total_tokens > 0, "应该有 token 使用记录"
    print("测试通过！")


async def main():
    await test_simple_chat()
    await test_conversation_history()
    await test_usage_tracking()
    print("\n" + "=" * 50)
    print("所有测试通过！")
    print("=" * 50)


if __name__ == "__main__":
    asyncio.run(main())
