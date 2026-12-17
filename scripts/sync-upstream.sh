#!/usr/bin/env bash
# sync-upstream.sh — 一键同步上游：fetch → 快进 sync/main → 合并进 main → 补丁审计
# 用法: ./scripts/sync-upstream.sh [tag]
#   tag 省略则同步到 upstream/main HEAD；建议传稳定 tag，如 1.11.0
set -euo pipefail

TAG="${1:-upstream/main}"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

die() { echo "[sync] 错误: $*" >&2; exit 1; }

# --- 前置检查 ---
command -v git >/dev/null || die "未找到 git"
git remote get-url upstream >/dev/null 2>&1 || die "未配置 upstream 远程，请先: git remote add upstream https://github.com/tx7do/go-wind-admin.git"
[ -n "$(git status --porcelain)" ] && die "工作区不干净，请先提交或暂存改动"

CUR="$(git branch --show-current)"
[ "$CUR" = "main" ] || die "请在 main 分支执行（当前: $CUR）"
git show-ref --verify --quiet refs/heads/sync/main || die "缺少 sync/main 分支"

# 校验目标 ref 存在
git rev-parse --verify --quiet "$TAG^{commit}" >/dev/null || die "目标 ref 不存在: $TAG（是否已 fetch？脚本会自动 fetch）"

echo "[sync] 1/4 拉取上游（含 tag）..."
git fetch upstream --tags

echo "[sync] 2/4 快进 sync/main 到 $TAG ..."
git checkout sync/main
# sync/main 必须是干净镜像：拒绝非快进，避免有人误改镜像分支
if ! git merge --ff-only "$TAG"; then
    echo "[sync] sync/main 无法快进到 $TAG。" >&2
    echo "[sync] 可能 sync/main 被本地改动过。修复方式：确认无本地提交后 git reset --hard $TAG" >&2
    die "sync/main 镜像被污染，已中止"
fi

echo "[sync] 3/4 合并 sync/main → main ..."
git checkout main
if ! git merge --no-ff sync/main -m "chore: sync upstream $TAG"; then
    echo "" >&2
    echo "[sync] 合并出现冲突，已停在有冲突状态。请按以下顺序处理：" >&2
    echo "  1) 解决冲突（lockfile / api/generated 不要手解，见 CONTRIBUTING-FORK.md §3）" >&2
    echo "  2) 重新生成: make -C backend gen && make -C backend ts" >&2
    echo "  3) 更新 UPSTREAM-PATCHES.md" >&2
    echo "  4) git add . && git commit" >&2
    exit 2
fi

echo "[sync] 4/4 补丁审计（sync/main..main 的差异文件）..."
echo "------------------------------------------------------------"
git diff --name-status sync/main..main
echo "------------------------------------------------------------"
echo "[sync] 完成。请对照 UPSTREAM-PATCHES.md 逐条核对，然后跑门禁："
echo "  make -C backend test && ./scripts/check-generated.sh"
