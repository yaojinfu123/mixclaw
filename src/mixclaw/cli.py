"""MixClaw CLI - 简单命令行交互界面。"""

import asyncio
import logging
import sys
from pathlib import Path

from mixclaw.coreEngine import (
    init_config,
    QueryEngine,
    OpenAIClient,
    AssistantTextDelta,
    AssistantTurnComplete,
    StatusEvent,
    ErrorEvent,
)

logging.basicConfig(
    level=logging.WARNING,
    format="%(message)s",
)


async def chat_loop(engine: QueryEngine) -> None:
    """聊天循环。"""
    print("\n输入问题开始对话，输入 'quit' 或 'exit' 退出\n")

    while True:
        try:
            user_input = input("你: ").strip()
        except (EOFError, KeyboardInterrupt):
            print("\n再见!")
            break

        if not user_input:
            continue

        if user_input.lower() in ("quit", "exit", "q"):
            print("再见!")
            break

        if user_input.lower() == "clear":
            engine.clear()
            print("对话已清空\n")
            continue

        print("助手: ", end="", flush=True)

        try:
            async for event in engine.submit_message(user_input):
                if isinstance(event, StatusEvent):
                    continue
                elif isinstance(event, AssistantTextDelta):
                    print(event.text, end="", flush=True)
                elif isinstance(event, AssistantTurnComplete):
                    print()
                    print(f"\n[Tokens: {event.usage.total_tokens}]")
                elif isinstance(event, ErrorEvent):
                    print(f"\n错误: {event.message}")
        except Exception as e:
            print(f"\n错误: {e}")

        print()


async def main() -> None:
    """主入口。"""
    print("=" * 50)
    print("MixClaw CLI - AI 助手")
    print("=" * 50)

    env_path = Path(__file__).parent.parent.parent / "env.json"
    if not env_path.exists():
        env_path = Path.cwd() / "env.json"

    if not env_path.exists():
        print("错误: 未找到 env.json 配置文件")
        print("请在项目根目录创建 env.json:")
        print('''
{
    "model": "deepseek-v3.2",
    "apiKey": "你的API密钥",
    "apiBase": "https://dashscope.aliyuncs.com/compatible-mode/v1"
}
''')
        sys.exit(1)

    config = init_config(env_path)
    print(f"模型: {config.model}")
    print(f"API: {config.api_base}")
    print("=" * 50)

    client = OpenAIClient()
    engine = QueryEngine(
        api_client=client,
        cwd=".",
        model=config.model,
        system_prompt="你是一个友好的 AI 助手，用中文回答问题。",
        max_turns=8,
    )

    await chat_loop(engine)


if __name__ == "__main__":
    asyncio.run(main())
