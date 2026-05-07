"""使用 env.json 配置测试 DeepSeek。

运行前确保 env.json 文件存在。
"""

import asyncio
import logging
from mixclaw.coreEngine import (
    init_config,
    get_config,
    QueryEngine,
    OpenAIClient,
    AssistantTextDelta,
    AssistantTurnComplete,
)

logging.basicConfig(level=logging.INFO)


async def main():
    print("=" * 50)
    print("DeepSeek 测试 (通过 env.json 配置)")
    print("=" * 50)

    config = init_config("d:/aworktoday/mixclaw/env.json")
    print(f"配置已加载:")
    print(f"  model: {config.model}")
    print(f"  api_base: {config.api_base}")
    print(f"  api_key: {config.api_key[:10]}...")
    print()

    client = OpenAIClient()
    engine = QueryEngine(
        api_client=client,
        cwd=".",
        model=config.model,
        system_prompt="你是一个友好的助手，用中文回答。",
        max_turns=1,
    )

    print("用户: 你好，请简单介绍一下你自己。")
    print("助手: ", end="", flush=True)

    async for event in engine.submit_message("你好，请简单介绍一下你自己。"):
        if isinstance(event, AssistantTextDelta):
            print(event.text, end="", flush=True)
        elif isinstance(event, AssistantTurnComplete):
            print()
            print(f"\n[Tokens: 输入={event.usage.input_tokens}, 输出={event.usage.output_tokens}]")

    print()
    print("=" * 50)
    print("测试完成!")
    print("=" * 50)


if __name__ == "__main__":
    asyncio.run(main())
