# DAILY-WORKFLOW.md — 日常开发速查

> 面向本 fork 的日常操作手册。目标：复杂规范不用记，照抄命令即可。
> 完整纪律见 [CONTRIBUTING-FORK.md](./CONTRIBUTING-FORK.md)，上游官方约定见
> [`docs/adopt-one-frontend.md` §7](./docs/adopt-one-frontend.md)。

## 场景零：开工前先了解项目现状

- **选型与端口**：后端 HTTP `:7788`、SSE `:7789`；前端只维护 **react**（dev `:15888`：`cd frontend/admin/react && npm run dev`），vue-element / vue-vben 目录保留但本 fork 不改。
- **依赖服务（本 fork 用 MariaDB，不是上游文档的 PostgreSQL）**：`cd backend && docker compose -f docker-compose.libs.yaml up -d` 起 mysql（MariaDB，`3306`，库 `gwc`，用户 `admin`）、redis（`6379`）、minio/SeaweedFS（`9000`/`9333`）。
- **本机后端配置**：联调配置在 `backend/app/admin/configs/`（已 gitignore，`data.yaml` 指向 `mysql ... 127.0.0.1:3306/gwc`，redis 为 `127.0.0.1:6379`）；仓库跟踪的 `backend/app/admin/service/configs/` 仍是上游默认值（postgres 容器名），不要把本机 DSN 提交进去。注意 `gow run admin` 会显式传 `-c app/admin/service/configs`，若启动后连不上本机 MariaDB，先核对实际加载的配置目录。
- **默认账号**：`admin / Abcd@1234`（全新播种）；验证码答案可在 Redis 读 `gowind:captcha:<captchaId>`。
- **已有业务模块样板**：`region` 区域管理（平台全局参考数据、无 `tenant_id`、单表自引用树、平台专属端点、菜单/接口同步 + 种子 SQL）——新增业务模块可对照其 proto / repo / service / react 页面 / `FORK-PATCH` 登记点。
- **动工前必读对应文档**：新增整个模块 → `docs/crud_module_guide/` + `docs/ai_collaboration.md`；已有资源加字段 → `docs/field_change_guide.md`；业务表按部门/人员隔离 → `docs/data_scope_design.md` §9；租户/菜单/接口同步 → `docs/tenant_isolation.md` 与根 `AGENTS.md` 铁律；关闭守卫/查询规范等见 `AGENTS.md` 文档索引。

## 场景一：开始写一个新业务

```bash
# 一条命令：从最新 main 切出 feat/<模块名> 分支并切换过去
./scripts/start-feature.sh order          # 例：订单模块 → feat/order
```

脚本会自动：检查工作区干净 → 切回 main → 对齐 origin/main → 创建并切换分支。
模块名规则：小写字母开头，只能用小写字母、数字、连字符。

## 场景二：日常写代码 → 提交 → 提 PR

```bash
# 1. 在 feat/xxx 分支上开发，代码落在业务自由区（记住三区：🟢自由 / 🟡登记 / 🔴禁改）
#    前端（react）代码放 frontend/admin/react/src/pages/app/<模块>/、src/api/hooks/<模块>.ts、
#    src/router/modules/<模块>.tsx、src/locales/<lang>/_modules/<模块>.json

# 2. 提交前自检（后端测试 + react 门禁 + 生成一致性）
make -C backend test
cd frontend/admin/react && npm run typecheck && cd -
./scripts/check-generated.sh

# 3. 提交并推送
git add .
git commit -m "feat(order): 新增订单列表"
git push origin feat/order

# 4. 到 GitHub 打开 feat/order → main 的 Pull Request
#    PR 会触发 fork guard：若手改了生成产物会被自动拦下
```

## 场景三：每两周同步一次上游（重要）

```bash
# 一条命令完成：fetch → 快进 sync/main → 合并进 main → 打印补丁审计清单
./scripts/sync-upstream.sh              # 同步到 upstream/main HEAD
./scripts/sync-upstream.sh 1.11.0        # 或指定稳定 tag（推荐）

# 然后按 CONTRIBUTING-FORK.md §3 收尾：
#   1) 若有冲突：解决 → make -C backend gen && make -C backend ts → git add && git commit
#   2) 对照 UPSTREAM-PATCHES.md 逐条核对补丁
#   3) 跑门禁：make -C backend test && ./scripts/check-generated.sh
#   4) 更新 UPSTREAM-PATCHES.md 的核对日期
```

> 节奏建议：每两周一次，别攒着。breaking 提交（如 `feat(frontend)!:`）出现时尽快跟。

## 场景四：手滑改到了生成产物

```bash
# 不要手动改 api/gen、Ent gen、src/api/generated 下的文件
# 改了源文件（.proto / schema）后重新生成即可：
make -C backend gen
make -C backend ts
./scripts/check-generated.sh            # 确认一致
```

## 命令速查表

| 我想做什么 | 命令 |
|---|---|
| 新建业务分支 | `./scripts/start-feature.sh <模块名>` |
| 同步上游 | `./scripts/sync-upstream.sh [tag]` |
| 提交前校验生成一致性 | `./scripts/check-generated.sh` |
| 后端测试 | `make -C backend test` |
| 前端(react)类型检查 | `cd frontend/admin/react && npm run typecheck` |
| 重新生成全部代码 | `make -C backend gen && make -C backend ts` |
| 看我相对上游改了哪些文件 | `git diff --name-status sync/main..main` |
| 登记一处受控修改 | 编辑 `UPSTREAM-PATCHES.md` |

## 三条铁律（记不住别的也要记住这个）

1. **`sync/main` 永远不动业务** —— 它只接收上游，谁改它谁负责。
2. **业务只写增量** —— 新模块放新目录，不原地改上游文件；要改就登记到 `UPSTREAM-PATCHES.md`。
3. **生成产物不手改** —— 改源文件重新生成；冲突时 lockfile 和 `api/generated` 都不要手解。
