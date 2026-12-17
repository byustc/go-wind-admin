#!/usr/bin/env bash
# check-generated.sh — 代码生成一致性校验：重新生成后若 git diff 非空则失败
# 用途：本地提交前手动跑，或接入 CI（防止有人手改生成产物）
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

die() { echo "[gen-check] 错误: $*" >&2; exit 1; }

echo "[gen-check] 重新生成代码..."
make -C backend gen
make -C backend ts

if ! git diff --exit-code --quiet; then
    echo "[gen-check] 失败：重新生成后存在差异，说明有人手改了生成产物，或生成不可复现。" >&2
    echo "[gen-check] 差异文件：" >&2
    git diff --name-status >&2
    exit 1
fi

echo "[gen-check] 通过：生成代码与提交一致。"
