#!/usr/bin/env bash
# start-feature.sh — 一键从 main 切出业务分支 feat/<模块名>
# 用法: ./scripts/start-feature.sh <模块名>
#   例: ./scripts/start-feature.sh order
# 模块名规则: 小写字母开头，仅含小写字母/数字/连字符
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

die() { echo "[feature] 错误: $*" >&2; exit 1; }

NAME="${1:-}"
[ -n "$NAME" ] || die "请提供模块名。用法: ./scripts/start-feature.sh <模块名>（如 order）"
[[ "$NAME" =~ ^[a-z][a-z0-9-]*$ ]] || die "模块名须小写字母开头，仅含小写字母/数字/连字符: $NAME"

BRANCH="feat/$NAME"

[ -z "$(git status --porcelain)" ] || die "工作区不干净，请先提交或暂存改动"
git show-ref --verify --quiet "refs/heads/$BRANCH" && die "分支已存在: $BRANCH"

CUR="$(git branch --show-current)"
if [ "$CUR" != "main" ]; then
    echo "[feature] 当前在 $CUR，先切回 main ..."
    git checkout main
fi
# 提示远端状态，但不强制 pull：本地 main 有未推送提交时 pull --ff-only 会失败
git fetch origin main --quiet 2>/dev/null || true
if git diff --quiet main..origin/main 2>/dev/null; then
    echo "[feature] 本地 main 与 origin/main 一致。"
else
    echo "[feature] 注意：本地 main 与 origin/main 有差异（本地领先或远端有新提交）。" >&2
    echo "[feature]   如需用远端最新基线，请先手动: git pull --ff-only origin main" >&2
fi

echo "[feature] 创建并切换到 $BRANCH ..."
git checkout -b "$BRANCH"

echo ""
echo "[feature] 已就绪，业务代码建议放置（本项目前端为 react，见 CONTRIBUTING-FORK.md §2）："
echo "  后端服务: backend/app/admin/service/internal/service/$NAME/"
echo "  proto:    backend/api/protos/ 下新增独立文件（勿改上游 .proto）"
echo "  前端:     frontend/admin/react/src/pages/app/$NAME/"
echo ""
echo "[feature] 完成后: git add . && git commit -m 'feat($NAME): ...' && git push origin $BRANCH"
echo "[feature] 然后在 GitHub 上向 main 提 PR。"
