# CONTRIBUTING-FORK.md — 本 fork 的二次开发规范

> 本文件是 `byustc/go-wind-admin` fork 的**开发纪律总纲**，与上游官方 runbook
> [`docs/adopt-one-frontend.md` §7](./docs/adopt-one-frontend.md) 对齐。
> 上游文件（`README*`、`docs/`、`AGENTS.md` 等）保持不动，升级时可干净覆盖。

## 1. 分支模型（三条线，各司其职）

| 分支 | 角色 | 纪律 |
|---|---|---|
| `sync/main` | 上游镜像 | 跟踪 `upstream/main`，**零业务改动**，只用来接收上游 |
| `main` | 集成分支 | 只做两件事：合并 `sync/main`、合并 `feat/*`；不直接写业务代码 |
| `feat/<模块>` | 业务开发 | 从 `main` 拉出，完成后 PR 回 `main` |
| `release/<版本>` | 版本冻结 | 从 `main` 切出，只修 bug，不再合入新功能 |

远程：`origin` = 你的 fork（可写），`upstream` = `tx7do/go-wind-admin`（只读，不 push）。

**核心不变量**：`sync/main` 永远等于"干净的上游"。只要它不被污染，升级就只是 merge。

## 2. 目录所有权（三区）

改代码前先判断落在哪个区：

- 🟢 **业务自由区**（放心新增，零冲突）
  - 后端：`backend/app/admin/service/internal/biz/<自己的模块>/`、新增独立 `.proto`
  - 前端：选中的那一端下 `src/pages/app/<自己的模块>/`、`src/api/hooks/<自己>.ts`、
    `src/locales/<lang>/_modules/<自己>.json`、`src/router/modules/<自己的域>.tsx`
  - 具体路径按所选前端见官方 runbook §7.1（react / vue-element / vue-vben 各有命名差异）
- 🟡 **受控修改区**（改了必须登记到 `UPSTREAM-PATCHES.md`）
  - `cmd/server/wiring_ent.go`、各 `configs/*.yaml`、已有 `.proto`、Ent schema
  - 原则：优先"新增文件 + 独立 wire set / 配置覆盖"，而非原地修改
  - 定制上游演示页：先**复制到自己的命名空间再改**，保留上游页可被干净覆盖（§7.2）
- 🔴 **禁止手改区**（生成产物，改了必被覆盖）
  - `backend/api/gen/go/**`、Ent 的 `gen/`、`frontend/**/src/api/generated/`
  - 只改 `.proto` / schema 后跑生成脚本：`make -C backend gen`、`make -C backend ts`

**前端三端处理**：保留三套目录，用构建配置决定启用哪套；**不要物理删除**其他两套，
否则上游升级前端时会产生 modify/delete 冲突。若一定要删，按官方 runbook §7.3 第三条统一 keep deleted。

## 3. 同步节奏（跟 tag，不跟日常 commit）

- 频率：**每两周**一个同步窗口；breaking 提交（`feat(frontend)!:` 等）尽快跟。
- 一键执行：`./scripts/sync-upstream.sh 1.11.0`（参数为上游 tag，省略则同步到 `upstream/main` HEAD）。
- 脚本做四件事：fetch → 快进 `sync/main` → 合并进 `main` → 打印补丁审计清单。
- **手动收尾**：解决冲突 → 跑生成 → 跑门禁 → 更新补丁清单 → 提交。

合并冲突三定律（来自官方 runbook §7.3）：

1. lockfile 不手解：手解 `package.json` 后删除 lockfile 重装重生成；
2. `api/generated/` 不手解：解完 proto 冲突后跑 `make -C backend ts` 重生成；
3. modify/delete 冲突（你删的上游页被改）：统一 `git rm` 保持删除。

## 4. 每次提交的 checklist

- [ ] 业务代码在 `feat/*` 分支，落在业务自由区；
- [ ] 受控修改区的每处改动都已登记到 `UPSTREAM-PATCHES.md`；
- [ ] 没有手改任何生成产物；
- [ ] 后端 `make -C backend test`、所选前端门禁（`npm run typecheck` 等）通过；
- [ ] 生成一致性检查通过：`./scripts/check-generated.sh`。

## 5. 与上游的关系

- 通用 bug 修复、机制改进 → 向上游提 PR，减少自己的补丁负担；
- 业务专属代码 → 只留在 fork，不要向上游提；
- 上游 MIT 协议允许闭源商用，fork 可保持私有。
