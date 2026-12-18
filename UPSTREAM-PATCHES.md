# UPSTREAM-PATCHES.md — 上游文件改动登记表

> 用途：记录本 fork 对**上游拥有文件**的每一处改动。每次同步上游后逐条核对——
> 仍需要的保留并 rebase，已被上游吸收的删除。这是防止"补丁幽灵"的核心清单。

## 登记规则

凡是修改了 `CONTRIBUTING-FORK.md` §2 中 🟡 受控修改区的任何文件，必须在此登记一行。
🟢 业务自由区的纯新增文件**不需要**登记。

| # | 文件 | 位置 / 标记 | 改动目的 | 业务模块 | 登记日期 | 上游是否已吸收 | 处理动作 |
|---|---|---|---|---|---|---|---|
| 1 | `backend/app/admin/service/internal/data/ent/schema/data_access_audit_log.go` | `Fields()` 中 `field.String("sql_text")` 增加 `SchemaType{mysql: mediumtext, postgres: text}`；新增 import `entgo.io/ent/dialect`；标记 `FORK-PATCH #1` | 上游未声明长度：PostgreSQL 下无长度 String 映射为 `text`（不限长），**MySQL/MariaDB 下默认 `varchar(255)`**；而审计包装器 `data/audit_driver_wrapper.go` 的 `collectMasked` 写入整条脱敏 SQL，几乎必然超 255 字符 → `Error 1406 (22001) Data too long for column 'sql_text'`，数据访问审计全量落库失败、asynq 任务反复重试。fork 开发库已切 MySQL，必须显式声明大文本类型（MySQL 取 `mediumtext` 而非 `text`，避免批量 SQL 再撞 64KB 上限） | audit（数据访问审计） | 2026-12-18 | 否 | **保留**。merge 后若上游已给该字段加 `MaxLen`/`SchemaType`，删除本条并回退本改动 |
| 2 | `backend/docker-compose.libs.yaml` | `services.postgres` 整块注释；新增 `services.mysql`（`mariadb:latest`，3306，库 `gwc`，用户 `admin`）；标记 `FORK-PATCH #2` | fork 生产环境用 MySQL，开发依赖同步改用 MariaDB（MySQL 兼容）。`docker compose -f docker-compose.libs.yaml config` 校验通过 | infra | 2026-12-18 | 否 | 保留；上游若调整 compose 结构需重放本块 |
| 3 | `backend/docker-compose.yaml` | `services.postgres` 注释、`services.mysql` 启用；标记 `FORK-PATCH #3` | 同上（整套编排版）。**2026-12-18 已修**：① `mysql` 块原为 3 空格缩进致 YAML 非法（`config` 报 `line 51: did not find expected key`）→ 改为标准 2/4 空格；② `command` 由裸多行标量改为列表（`--max-connections` 等，与 libs 版一致）；③ `admin-service.depends_on` 由已注释的 `postgres` 改为 `mysql`；④ 去掉 `container_name: mysql`（本机存在无关的独立 mysql 容器会撞名，默认名 `backend-mysql-1` 与 libs 版一致）；⑤ 去掉 MariaDB 不识别的 `ALLOW_EMPTY_PASSWORD`。校验：`docker compose -f docker-compose.yaml config --quiet` 通过、`--services` = minio/mysql/redis/admin-service、`up --dry-run` 通过（不实际创建容器） | infra | 2026-12-18 | 否 | 保留；上游若调整 compose 结构需重放本块 |
| 4 | `frontend/admin/react/src/pages/core/auth/login/index.tsx` | `CaptchaField` 的 `Input`：`onChange` 转大写 + `style.textTransform='uppercase'`；提交处 `(values.captcha ?? '').toUpperCase()`；标记 `FORK-PATCH #4` | 后端验证码答案恒为大写且 `go-utils/captcha` 为明文严格比较（大小写敏感），中文输入法下输入小写恒 `CAPTCHA_INVALID` | auth（登录） | 2026-12-18 | 否 | 保留；上游若在机制层（`@go-wind/admin-react`）做大小写归一，删除本条 |
| 5 | `backend/api/buf.gen.yaml` | `managed.override` 新增 `region/service/v1` → `go-wind-admin/api/gen/go/region/service/v1;regionpb`；标记 `FORK-PATCH #5` | 新增 region 源领域 proto 包需要 go_package 覆盖，否则落默认前缀且包名不合本仓约定 | region（区域管理） | 2026-12-19 | 否 | 保留；上游若调整 managed 覆盖结构需重放 |
| 6 | `backend/app/admin/service/cmd/server/wiring_ent.go` | `register:repo` / `register:service` / `register:rest-arg` 三个锚点后各加一行（`regionRepo` / `regionService` / 实参）；标记 `FORK-PATCH #6` | 装配区域模块仓储与服务（手写 DI） | region | 2026-12-19 | 否 | 保留 |
| 7 | `backend/app/admin/service/internal/server/rest_server.go` | `register:param` 锚点后加 `regionService` 形参 + `RegisterRegionServiceHTTPServer`；标记 `FORK-PATCH #7` | 注册区域模块 REST 路由 | region | 2026-12-19 | 否 | 保留 |
| 8 | `backend/pkg/constants/module_mapping.go` | `ServiceTagToBusinessModule` 新增 `"RegionService": identityV1.Module_SYSTEM`；标记 `FORK-PATCH #8` | 不登记会让 region 端点 `business_module=UNSPECIFIED`，租户侧 fail-closed 403 | region | 2026-12-19 | 否 | 保留 |
| 9 | `backend/pkg/constants/default_data.go` | `TenantManagerDeniedApiPrefixes` 新增 `"/admin/v1/regions"`；标记 `FORK-PATCH #9` | 区域管理是平台专属端点，租户管理员模板不可见（写操作另有 service 层 `requirePlatformAdmin` 闸门） | region | 2026-12-19 | 否 | 保留；若日后要开放租户只读，删除本条（写闸门保留） |
| 10 | `frontend/admin/react/src/router/modules/system.tsx` | 系统管理子路由新增 `region`（`/system/region`，`authority: ['sys:platform_admin']`，order 13）；标记 `FORK-PATCH #10` | 区域管理页面入口；菜单经「菜单同步」MERGE 推送，**不改后端 `DefaultMenus`** | region | 2026-12-19 | 否 | 保留 |
| 11 | `backend/app/admin/service/internal/data/ent/schema/region.go` | 新增 Ent schema（fork 规范把 Ent schema 列为受控区） | 行政区划表 `sys_regions`：平台全局参考数据（**无 tenant_id**）、单表自引用树（`mixin.Tree64`）、`code` 唯一、`level` 枚举、`letter`/`spelling`/`acronym`（长度按源数据实测放宽：spelling 64 / acronym 16） | region | 2026-12-19 | 否 | 保留 |

## merge 时如何识别（同步上游后必做）

1. **检索标记**：受控区的补丁在源码里都带 `FORK-PATCH(UPSTREAM-PATCHES #N)` 注释，
   merge 前后用下面命令定位与核对：

   ```bash
   git grep -n "FORK-PATCH"                     # 当前工作区/HEAD 里还剩哪些补丁
   git grep -n "FORK-PATCH" sync/main           # 上游是否已自带等价标记（通常不会有）
   git diff --name-status sync/main..main       # 本表文件是否仍在 diff 中
   ```

   标记与条目对应：`#1` ent schema `sql_text`、`#2` libs compose、`#3` 整套 compose、`#4` react 登录页、
   `#5` buf.gen.yaml、`#6` wiring_ent.go、`#7` rest_server.go、`#8` module_mapping.go、
   `#9` default_data.go 黑名单、`#10` react system 路由、`#11` region Ent schema（新增文件，无标记）。
2. **逐条判定**：本表文件仍在 diff → 保留；不在 diff（上游已提供等价能力）→ 删除本表条目并回退改动。
3. **生成产物不手解**：`ent/**`、`api/gen/go/**`、各端 `src/api/generated/**`、内嵌 `assets/openapi.yaml`
   属 🔴 区，冲突时解完 proto/schema 后重跑 `gow ent` / `gow api` / `make openapi` / `make ts` 重生成。
4. **无标记的改动**（文档 / 工具类，见下节）靠本表文件路径核对即可。

### 随生成产物变化（不单独登记；merge 冲突不手解）

- `backend/app/admin/service/internal/data/ent/migrate/schema.go` 等：条目 #1（`sql_text` 的 `SchemaType`）
  与条目 #11（`sys_regions` 整表）的生成产物。
- `backend/api/gen/go/region/**`、`backend/api/gen/go/admin/service/v1/i_region*`：region proto 的生成产物。
- `backend/app/admin/service/cmd/server/assets/openapi.yaml`：region 端点（**接口同步读的是打进二进制的这份文件，
  新 proto 必须先 `make openapi` 再重启，否则同步"成功"而端点不在表里**）。
- `frontend/admin/{react,vue-element,vue-vben}/src/api/generated/admin/service/v1/index.ts`：`make ts` 产物
  （fork 只维护 react，但三端产物都会变、需一起提交）。

### 文档 / 工具类上游文件改动（无标记，不影响运行，可随上游覆盖后重放）

| 文件 | 改动 | 处理动作 |
|---|---|---|
| `AGENTS.md` | 数据权限条目追加 §9「业务表接入实战」指引 | 保留（纯文档） |
| `docs/data_scope_design.md` | 新增 §9「业务表接入实战（可直接照抄）」；§1–§8 编号不动（有跨文档按节号引用） | 保留 |
| `docs/README.md`、`docs/crud_module_guide/README.md` | 同步 §9 索引 / 验收清单一条 | 保留 |
| `.gitignore` | 追加 `.wor`、`.zcode-tmp/*`、`.workbuddy/*` | 保留（fork 本地工具目录） |

### 本 fork 新增的自由区文件（无需登记，仅供盘点）

- 后端：`api/protos/region/service/v1/{region,region_error}.proto`、`api/protos/admin/service/v1/i_region.proto`、
  `internal/data/region_repo.go`、`internal/data/region_repo_sqlite_test.go`、`internal/service/region_service.go`
- 前端（react）：`src/api/hooks/region.ts`、`src/pages/app/system/region/{index.tsx,RegionDrawer.tsx,constants.ts}`、
  `src/locales/{zh-CN,en-US}/_modules/region.json`、`src/locales/{zh-CN,en-US}/_core/routes/region.json`
- 数据：`backend/sql/dict-seed-inv-prom.sql`（字典种子）、`backend/sql/region-seed-inv-prom.sql`（区域种子）

### 已知但**未修**的同类风险（测到报错再逐个处理）

MySQL 下无长度声明的 `field.String` 一律是 `varchar(255)`（PG 下是 `text`）。全仓 253 个 `field.String`
中有 57 个无 `SchemaType`/`MaxLen`；除 #1 已修外，下列字段在写入长内容时会出现同样的 `Error 1406`：

`internal_message.content`、`api_audit_log.request_body`、`api_audit_log.reason`、
`notification_template.content_template` / `title_template`、`notification_channel.webhook_payload_template`、
`notification_rule.webhook_payload_template`、`workflow_definition.node_config`、`workflow_instance.form_data`、
`policy_evaluation_log.scope_sql` / `evaluation_context` / `effect_details`、`config.value`、`login_policy.value`、
`dict_entry.entry_value` 等。

处理约定：**先按日志实测触发再逐个修**（同一改法：加 `SchemaType` 或 `MaxLen` → `gow ent` → 重启自动 ALTER），
每修一处在本表新增一行并加 `FORK-PATCH #N` 标记；不要一次性批量改，避免无谓的 ALTER 与 merge 面。

> 区域模块（#11）已按此约定显式声明长度：`code` 6、`letter` 1、`spelling` 64、`acronym` 16
> （源表 DDL 写的 20/4 与实际数据不符——实测最长 30/8，源库非严格模式截断过）。

## 同步核对流程

1. 执行 `./scripts/sync-upstream.sh <tag>` 后，脚本会打印 `git diff --name-status sync/main..main`。
2. 对照本表逐条检查：表中每个文件是否仍出现在 diff 中？
   - 仍在 → 保留，确认无冲突；
   - 不在 → 说明上游已提供等价能力，删除本表条目并回退你的改动。
3. diff 中出现但**本表未登记**的受控文件 → 有人违规改动，补登记或回退。

## 统计

- 当前登记条目数：11（受控修改区；#1–#10 带 `FORK-PATCH` 标记，#11 为新增 Ent schema 文件）；另有 4 个文档/工具类文件改动（无标记）
- 上次核对日期：2026-12-19（尚未与上游同步过；`sync/main` 落后于上游）
