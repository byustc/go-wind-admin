# 数据权限范围（角色级 Data Scope）设计文档

> V1 已落地并完成端到端验证（2026-09-11）。本文档是数据权限的唯一权威说明：
> 五档语义、多角色聚合、执行层接入、运维注意与边界。

## 1. 概述

角色级数据范围（若依/JeecgBoot 式）回答"**用户能看到哪些业务行**"：
管理员给角色配置一个范围档位，登录时把用户所有角色的范围**聚合成并集**写进令牌，
查询时由数据层按令牌注入行级过滤谓词。

与既有两套机制的关系：

| 机制 | 管什么 | 层 |
| --- | --- | --- |
| 租户隔离（TenantPrivacy） | 行属于哪个**租户**（tenant_id 列） | ent 隐私层，mixin 编译进全部表 |
| authz 引擎（casbin/opa） | 用户能否调用某个**接口/操作** | HTTP 中间件 + 策略引擎 |
| **数据范围（本文）** | 租户内能看到哪些**业务行** | ent 查询隐私规则（逐表 opt-in） |

三者正交叠加：先过 authz（接口级），再过租户闸门（行级租户），最后过数据范围（行级组织/个人）。

## 2. 五档语义

`identity.service.v1.DataScope`（与若依一一对应）：

| 档位 | proto 值 | 语义 | 行级谓词 |
| --- | --- | --- | --- |
| 全部 | `ALL` | 租户内全部 | 无（放行） |
| 本部门 | `UNIT_ONLY` | 用户所属组织单元 | `org_unit_id IN (own units)` |
| 本部门及以下 | `UNIT_AND_CHILD` | 所属单元 + 全部后代 | `org_unit_id IN (own ∪ descendants)` |
| 自定义 | `SELECTED_UNITS` | 角色配置的单元集（`sys_role_org_units`） | `org_unit_id IN (configured)` |
| 仅本人 | `SELF` | 自己创建的行 | `created_by = uid` |
| 未指定 | `DATA_SCOPE_UNSPECIFIED` | 防御值，**不对外配置** | 聚合后剔除，空集 → fail-closed 拒绝 |

存储：

- `sys_roles.data_scope` 枚举列，默认 `ALL`（存量行迁移时回填 ALL，上线零行为变化）；
- `sys_role_org_units`（role_id + org_unit_id，租户内唯一）承载 SELECTED_UNITS 的自定义单元集，
  由 `RoleOrgUnitRepo` 维护（写入时校验单元与本角色同租户，跨租户注入 400 拒绝）。

## 3. 登录聚合与令牌承载

登录/刷新令牌时（`AuthenticationService.aggregateDataScopes`）把用户全部角色的档位聚合：

1. **平台上下文**（tid=0）：整体 `[ALL]`，不参与任何档位约束。
2. 任一角色 `ALL` → 整体 `[ALL]`（主导）。
3. 其余取**活动类型并集**：`SELF` 与 `UNIT_*` 可共存；`UNIT_ONLY`/`UNIT_AND_CHILD`/`SELECTED_UNITS`
   的单元目标集为各角色贡献的**并集**（本部门取用户所属单元；及以下再做 path 前缀展开；
   自定义取各角色配置集，全部按令牌租户过滤——登录上下文绕过租户隐私层，显式租户谓词是唯一防线）。
4. **退化**（fail-closed，宁可拒绝不可放行）：
   - 单元目标集超过 256（`maxDataScopeUnitIds`，防令牌膨胀）→ 整体 `[UNSPECIFIED]` + error 日志；
   - 无任何有效活动类型（含 UNIT 类目标集为空）→ `[UNSPECIFIED]` + error 日志；
   - `[UNSPECIFIED]` 在 viewer 构建侧剔除为空集，库规则按 "no data scope defined" 拒绝。

令牌承载（`UserTokenPayload` / `OperatorMetadata` 同构）：

| claim | 字段 | 说明 |
| --- | --- | --- |
| `ds` | `data_scope` | 旧单值（过渡保留）。聚合结果恰为 [ALL]/[SELF] 时镜像写入 |
| `dss` | `data_scopes` | 聚合活动类型名数组 |
| `dsu` | `data_scope_unit_ids` | UNIT 类目标集并集（逗号连接十进制串） |

解析端兼容旧令牌：只有 `ds` 时按单元素回退；`dss` 中的 UNSPECIFIED 剔除。
**配置变更最迟随下次刷新令牌生效**（refresh 重跑聚合），时延上限 = access token TTL。

## 4. 执行层

- 核心规则：go-crud `rule.PermissionRule` —— 平台/系统上下文放行；缺 Viewer 拒绝；
  无 scope / 显式 None 拒绝；ALL 放行；SELF 注入 `created_by = uid`；UNIT 注入
  `org_unit_id IN (targets)`；多 scope 以 OR 并集。
- 挂载方式：`schema/data_scope_guard.go` 提供 `DataScopeQueryPolicy`（仅查询侧，V1）
  与组合策略 `TenantAndDataScopePolicy`（租户变更防护 + 数据范围查询过滤）。
- **V1 试点表：`sys_positions`（岗位）** —— 唯一同时具备 `created_by` 与 `org_unit_id`
  两列的表。岗位列表随档位严格过滤（有守卫矩阵单测 + e2e 覆盖）。

### 新表接入步骤（R2 逐表 opt-in）

1. 确认实体同时具备 `created_by`（OperatorID mixin）与 `org_unit_id` 两列——缺列会在谓词注入时
   引发运行时错误；
2. 实体 `Policy()` 改返 `TenantAndDataScopePolicy{}`
   （参照 `schema/position.go`）；
3. `gow ent` 重新生成，补守卫单测（参照 `data_scope_guard_test.go` 的 (单元×创建人) 矩阵范式）；
4. 变更侧（Update/Delete）行级过滤为 R2 范围， V1 全部不挂。

> 以上是机制骨架。**业务表要真正落地，按 [§9 业务表接入实战](#9-业务表接入实战可直接照抄) 逐条执行**——
> 那节补齐了这里没写的三件事：判档（该不该接）、**写入侧 `org_unit_id` 谁填**（不填则数据对 UNIT 档用户"凭空消失"）、
> 变更侧不设防的越权风险与自保写法。

## 5. 组织单元物化路径（path 列）约定

`UNIT_AND_CHILD` 的后代展开依赖 `sys_org_units.path` 前缀匹配，约定：

- **根节点**：`/ID/`（各根前缀互不相同）；
- **子孙**：`/父路径/ID/`，如 `/26/27/`。

注意：go-crud 的 `ComputeTreePath` 对空父路径返回 `"/"`，会让所有根节点共享同一前缀、
使前缀展开误匹配全表——`OrgUnitRepo.setTreePath` 已改用自带约定（`computeUnitTreePath`），
且 `Update` 在 `parent_id` 变更后按 parent 链 BFS 重算子树路径（`relocateSubtree`，
顺带自愈历史脏数据，含移入自身后代成环检测）。

**权限组（`sys_permission_groups`）同款维护**：proto 注释的格式
`/1/10/101/（包含自身且首尾带/）` 与上述约定一致，repo 四处已接线——
`Create.setTreePath` 根节点 `/ID/`、`Update` 改父后 `relocateSubtree`、
同步流 `BatchCreate` 后从批内根补算 + `UpdateParentIDs` 重算受影响子树
（事务内走 `tx.Client()` 保证读到未提交的新父关系）。
该 path 当前无运行时读方（组树按 parent_id 构建），属防御性修复。

**两棵树的删除语义**（与 path 维护直接相关）：

- 组织单元：应用层级联——递归收集整棵子树一并删除，无幸存节点故无需重建路径。
  删除前守卫：子树内仍有岗位（`org_unit_id NOT NULL`，无 DB 外键兜底）时 400 拒绝；
  用户↔单元绑定行（`sys_user_org_units`）随子树清理（纯绑定，用户不受影响）。
- 权限组：repo 只删本行，直接子级由 DB 外键 `OnDelete SetNull` 提升为根——
  幸存子树的 path 前缀仍然自洽（无需重建），但违反根节点 `/ID/` 约定，
  后续改父时 `relocateSubtree` 会自动重算自愈。删除前守卫：存在子分组或
  分组下仍有权限点时 400 拒绝（权限点 `group_id` 可空且无 DB 外键）。

**存量数据修复**（历史行 path 均为 "/"，已部署实例执行一次；两表同构）：

```sql
-- 按层级自根向叶执行；根节点：
update sys_org_units set path = '/' || id || '/' where parent_id is null and path <> '/' || id || '/';
-- 每个子节点（父路径已知后）：
update sys_org_units c set path = p.path || c.id || '/'
from sys_org_units p where c.parent_id = p.id and c.path <> p.path || c.id || '/';
-- 反复执行直至影响 0 行（自根向叶逐层收敛）
```

## 6. 三端管理界面

- 角色列表新增「数据权限范围」列（Tag 颜色语义三端一致：ALL=red、UNIT_AND_CHILD=blue、
  UNIT_ONLY=orange、SELECTED_UNITS=purple、SELF=default/灰）。
- 角色（新建/编辑）抽屉新增「数据权限范围」下拉（五档，不列 UNSPECIFIED、必填不可清空）；
  选 `SELECTED_UNITS` 时渲染「授权组织单元」勾选树（react=antd Tree、vue-element=ElTree、
  vben=ApiTree），提交走 Role 消息的 `org_units` 关联字段（与 permissions 关联同形态：
  `update_mask` 带 `orgUnits` 即整体替换，含清空场景；不带则维持既有集）。
- i18n：react `_modules/role.json`；vue-element `pages/role.json` + `enum.json` 的
  `role.dataScope`；vben `page.json` 的 `role.*` + 既有 `enum.json role.dataScope`。

## 7. 运维注意

1. **新端点与 Api 表**：本特性未新增管理端点（org_units 走 Role 消息内联关联），
   已部署实例**无需**接口同步；但 R2 新接入表如有新端点，仍须在管理页「接口同步」
   触发全量重建，否则租户闸门 fail-closed 403。
2. **生效时延**：档位变更对已登录用户最迟随下次刷新令牌生效（access token TTL 内）；
   需要立即生效可强制下线（在线用户管理）。
3. **单元集上限 256**：超过即整体退化拒绝并记 error 日志，调整大组织配置时留意。
4. **存量兼容**：迁移把全部存量角色回填 ALL，升级后行为零变化；旧令牌（仅 ds 声明）
   解析按单元素回退，过渡期后可下线 ds 单值轨道。

## 8. 边界（V1 不做）

- 变更侧（Update/Delete）行级过滤（R2）；
- assignment 级覆盖语义（`user_role.proto` / `membership_role.proto` 的 `data_scope = 80`
  为遗留字段，无存储无链路，已注释标记，接入前需完整设计）；
- 其余表接入（R2 逐表 opt-in，见第 4 节步骤）；authz 引擎联动；令牌内容对前端透出。

---

## 9. 业务表接入实战（可直接照抄）

本节面向"我有一张业务表，想让不同部门/不同人看到的列表不一样"的需求。
**适用范围**：本机制是 **ent 隐私层**实现，只对 ent 后端生效；
`internal/data/gorm/` 下的同构 repo 不受其约束（走 gorm 后端时需自行实现等价过滤）。

### 9.1 先判档：这张表该不该接

| 情形 | 建议 | 理由 |
|---|---|---|
| 平台/系统级元数据（菜单、字典、参数、审计日志、任务定义…） | **不接** | 挂了之后运维与审计人员会看不到自己该看的数据 |
| 租户内全员可见的公共数据（公告、字典项、模板…） | **不接** | 档位只会制造"为什么少了几条"的排查成本 |
| 按部门归属的业务数据（工单、合同、客户、资产、库存…） | **接** | 数据范围正是为此设计 |
| 只有"本人"概念、完全没有部门概念 | 可只靠 `SELF` 档，但**两列仍都要有** | 策略要求列齐备，见 9.2 |

**只要挂了策略，表就进入 fail-closed 模式**：聚合异常或无有效档位时查询直接被拒（§3 阶段三）。
没想清楚"谁该看到什么"之前，不要给平台元数据表挂策略。

### 9.2 两列前置（硬性，缺列即运行时错误）

| 列 | 来源 | 说明 |
|---|---|---|
| `created_by` | `mixin.OperatorID64{}` **已自带**（`ent/schema/position.go:111`），不用自己加 | 承载 `SELF` 档谓词 |
| `org_unit_id` | **必须在 `Fields()` 显式加**（`ent/schema/position.go:43-45`） | 承载 `UNIT_*` / `SELECTED_UNITS` 档谓词；建议同时加索引（`position.go:137-141`） |

```go
field.Int64("org_unit_id").
    Comment("所属组织单元ID").
    Nillable(),
```

缺任一列，谓词注入时会**运行时错误**而非编译错误——单测必须覆盖到（9.5）。

### 9.3 五步接入

1. **schema 加列**：按 9.2 加 `org_unit_id` + 索引，确认 `Mixin()` 里已有 `mixin.OperatorID64{}`。
2. **改策略**：实体 `Policy()` 从 `&TenantMutationGuardPolicy{}` 改为 `&TenantAndDataScopePolicy{}`
   （`ent/schema/position.go:187-189`）。**`gow generate` 生成的 schema 默认只挂租户防护，必须手改这一步。**
3. **重新生成**：`gow ent admin`（或 `gow ent`）。生成产物同样要提交。
4. **写入侧接线**：repo 的 `Create` / `Update` 显式写 `org_unit_id` 与 `created_by`
   （`internal/data/position_repo.go:244`、`:301`、`:258`）——详见 9.4。
5. **补守卫单测**：照抄 `internal/data/ent/data_scope_guard_test.go` 的矩阵范式（9.5）。

### 9.4 写入侧：必须自己做的三件事

V1 的数据范围**只过滤查询**（`DataScopeQueryPolicy.EvalMutation` 直接返回 nil，
`schema/data_scope_guard.go:37-40`），写入路径完全不管。因此：

1. **`org_unit_id` 不会被自动填充。** 试点表的写法是**由调用方提交、repo 原样写入**
   （`position_repo.go:244` 的 `SetOrgUnitID(req.Data.GetOrgUnitId())`），后端不校验它是否在当前用户的可见范围内。
   - 后果：漏填 → 该行对所有 `UNIT_*` / `SELECTED_UNITS` 档用户**不可见**（数据"凭空消失"）；
     填错 → 落到别的部门去。
   - 想要"默认当前用户所在部门"：在 **service 层**从 `sys_user_org_units` 解析主单元后再写入，
     不要指望数据层兜底。
2. **`created_by` 必须有值**，否则 `SELF` 档用户连自己刚建的行都看不到。
3. **Update / Delete 不受数据范围约束**——变更侧只挂了租户防护（`TenantAndDataScopePolicy.EvalMutation`，
   `data_scope_guard.go:57-59`）。**知道行 ID 的人可以修改/删除别的部门、别的同事的数据。**
   业务上要防越权，必须在 service 层自行校验；跨租户校验可直接照抄
   `internal/data/role_org_unit_repo.go:38-60` 的 `validateOrgUnitsInTenant` 写法
   （显式 tenant 谓词 + count 比对，平台上下文下同样生效）。

### 9.5 验收清单

- [ ] `created_by`（mixin）与 `org_unit_id`（Fields）两列齐备，索引已加
- [ ] `Policy()` 返回 `&TenantAndDataScopePolicy{}`，且已 `gow ent` 重新生成
- [ ] 守卫单测覆盖矩阵：ALL / UNIT / SELF / UNIT∪SELF 并集 / 显式 None 拒绝 / 无 scope 拒绝 /
      平台上下文（tid=0）放行 / 跨租户不可见（范式见 `data_scope_guard_test.go:118-175`）
- [ ] **列表与计数都按档位过滤**：`Count` 与 `List` 都走 ent Query，隐私层自动生效，
      但要确认自定义的聚合/统计 SQL 没有绕开 ent client
- [ ] 写入侧 `org_unit_id` / `created_by` 实测有值（用两个不同档位的账号各建一行对比）
- [ ] 档位变更的生效时延已确认（最迟下次刷新令牌，§7.2；需立即生效则强制下线）
- [ ] 若同时新增了端点：已部署实例在管理页触发「接口同步」，否则租户闸门 fail-closed 403

> 单测注意：`data_scope_guard_test.go` 是**环境门控的集成测试**——连不上 PG 时 `t.Skipf`
> （`:56-62`），可用 `GUARD_TEST_PG_DSN` 覆盖 DSN。别把"跳过"当成"通过"。

### 9.6 常见坑速查

| 症状 | 原因 |
|---|---|
| 查询直接报错、列表打不开 | 两列缺一（9.2），或档位聚合退化成 `UNSPECIFIED`（§3 阶段三，fail-closed） |
| 配了档位但列表没变化 | 表没挂 `TenantAndDataScopePolicy`（生成器默认只挂租户防护，9.3 第 2 步） |
| 数据"凭空消失"、只有本人看得到 | 写入时没填 `org_unit_id`（9.4 第 1 条） |
| 改了别人的数据没被拦 | 变更侧 V1 不设防（9.4 第 3 条） |
| "本部门及以下"看到全公司 | `sys_org_units.path` 存量行是 `"/"`，前缀展开误匹配全表（§5 修复 SQL） |
| 大组织用户全部查不到 | 单元目标集超过 256（`maxDataScopeUnitIds`）整体退化拒绝（§3、§7.3） |
| 单测一直是绿的但没验证 | PG 不可用时用例被 skip（9.5） |

