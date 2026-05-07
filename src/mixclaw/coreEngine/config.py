"""配置管理模块。

从 env.json 读取配置并设置环境变量。
"""

from __future__ import annotations

import json
import logging
import os
from dataclasses import dataclass
from pathlib import Path
from typing import Any

log = logging.getLogger(__name__)


@dataclass
class LLMConfig:
    """LLM 配置。"""

    model: str
    api_key: str
    api_base: str | None = None

    def to_env(self) -> None:
        """将配置写入环境变量。"""
        os.environ["MIXCLAW_MODEL"] = self.model
        os.environ["MIXCLAW_API_KEY"] = self.api_key
        if self.api_base:
            os.environ["MIXCLAW_API_BASE"] = self.api_base
        log.info(f"配置已写入环境变量: model={self.model}, api_base={self.api_base}")

    @classmethod
    def from_env(cls) -> "LLMConfig":
        """从环境变量读取配置。"""
        return cls(
            model=os.environ.get("MIXCLAW_MODEL", "gpt-4o-mini"),
            api_key=os.environ.get("MIXCLAW_API_KEY", ""),
            api_base=os.environ.get("MIXCLAW_API_BASE"),
        )


def find_env_file(start_path: str | Path | None = None) -> Path | None:
    """查找 env.json 文件。"""
    if start_path is None:
        start_path = Path.cwd()
    else:
        start_path = Path(start_path)

    current = start_path.resolve()
    for _ in range(10):
        env_path = current / "env.json"
        if env_path.exists():
            return env_path
        if current.parent == current:
            break
        current = current.parent

    return None


def load_env(env_path: str | Path | None = None) -> LLMConfig:
    """加载 env.json 配置。

    Args:
        env_path: env.json 文件路径，默认自动查找

    Returns:
        LLMConfig: 配置对象
    """
    if env_path is not None:
        path = Path(env_path)
    else:
        path = find_env_file()

    if path is None or not path.exists():
        log.warning("未找到 env.json 文件，使用环境变量或默认配置")
        return LLMConfig.from_env()

    try:
        with open(path, encoding="utf-8") as f:
            data = json.load(f)

        config = LLMConfig(
            model=data.get("model", "gpt-4o-mini"),
            api_key=data.get("apiKey", data.get("api_key", "")),
            api_base=data.get("apiBase", data.get("api_base")),
        )

        config.to_env()
        log.info(f"已加载配置文件: {path}")
        return config

    except Exception as e:
        log.error(f"加载配置文件失败: {e}")
        return LLMConfig.from_env()


_config: LLMConfig | None = None


def get_config() -> LLMConfig:
    """获取全局配置（单例）。"""
    global _config
    if _config is None:
        _config = load_env()
    return _config


def init_config(env_path: str | Path | None = None) -> LLMConfig:
    """初始化配置。

    Args:
        env_path: env.json 文件路径

    Returns:
        LLMConfig: 配置对象
    """
    global _config
    _config = load_env(env_path)
    return _config
