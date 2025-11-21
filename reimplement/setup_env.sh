#!/bin/bash

# AgentSDK 环境变量设置脚本

echo "=== AgentSDK 环境设置 ==="

# 检查 ANTHROPIC_AUTH_TOKEN
if [ -n "$ANTHROPIC_AUTH_TOKEN" ]; then
    echo "✅ 检测到 ANTHROPIC_AUTH_TOKEN"
    export ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN
    echo "✅ 已设置 ANTHROPIC_API_KEY=$ANTHROPIC_AUTH_TOKEN"
elif [ -n "$ANTHROPIC_API_KEY" ]; then
    echo "✅ 检测到 ANTHROPIC_API_KEY"
else
    echo "❌ 错误: 未找到 ANTHROPIC_AUTH_TOKEN 或 ANTHROPIC_API_KEY"
    echo ""
    echo "请设置其中之一："
    echo "  export ANTHROPIC_AUTH_TOKEN=sk-ant-xxx"
    echo "或"
    echo "  export ANTHROPIC_API_KEY=sk-ant-xxx"
    exit 1
fi

# 验证 API Key 格式
if [[ ! $ANTHROPIC_API_KEY == sk-ant-* ]]; then
    echo "⚠️  警告: API Key 格式可能不正确（应以 sk-ant- 开头）"
fi

echo ""
echo "当前 API Key: ${ANTHROPIC_API_KEY:0:20}..."
echo ""
echo "✅ 环境设置完成！可以开始使用了。"
echo ""
echo "使用方法："
echo "  source setup_env.sh"
