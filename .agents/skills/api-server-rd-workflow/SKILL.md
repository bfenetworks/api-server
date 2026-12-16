---
name: api-server-rd-workflow
description: 引导用户在 api-server 代码库（BFE 控制面）中完成一次完整的功能研发流程，包括需求对齐、接口文档与设计文档修改、代码实现、单元测试、MySQL 集成测试、schema 校验与回归验证。
---

# api-server 代码库研发流程

本 Skill 适用于在 `api-server/` 目录中新增或修改 BFE 控制面功能（产品线/集群/实例池/子集群/转发规则/证书/认证授权等 OpenAPI，以及 server_data_conf/gslb/cluster_table 等 InnerAPI 导出）的完整研发流程。

## 触发语

当用户提出以下类型请求时启用本流程：

- "我要实现 xxx 功能"
- "请帮我完成 xxx 的代码与测试"
- "请在 api-server 中增加/修改 xxx"
- "请修改 api-server 的 xxx"

## 执行原则

1. **分阶段暂停确认**：本流程将研发拆分为多个 Phase。每个 Phase 执行完毕后，必须暂停并等待用户确认"可以继续"后，再进入下一个 Phase。不要在未获得用户确认的情况下自动推进到下一阶段。
2. **Git 提交前确认**：在任何 `git commit`、`git push` 或其他会改变 Git 仓库状态的操作之前，必须先向用户说明变更内容并取得明确同意。禁止自动执行 Git 提交或推送。
3. **Git push 默认目标为 origin**：如果获得用户授权执行 `git push`，默认推送到 `origin` 远程仓库，不使用其他 remote，除非用户明确指定。

## 研发阶段

### Phase 0. 需求澄清与范围界定

1. 让用户明确：
   - 功能目标（一句话描述）
   - 验收标准（必须通过的测试/行为）
   - 影响范围（是否改 OpenAPI、是否改 InnerAPI 导出、是否改 `db_ddl.sql` 表结构、是否影响 BFE 数据面消费格式）
2. 判断是否为"非平凡改动"（多文件、有架构选择、用户偏好影响实现）：
   - 是 → 进入计划模式（plan mode），先出设计/plan 再执行。
   - 否 → 直接进入 Phase 1。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 1. 修改 modifications 文档

`api-server` 侧的非平凡改动必须在 `docs/zh_cn/modifications/` 留下修改说明，便于后续维护、审计与缺陷回溯。

1. 在 `docs/zh_cn/modifications/` 下新建日期化目录，例如：
   ```
   docs/zh_cn/modifications/2026-12-16-strict-param-validation/
   ```
2. 在该目录下创建：
   - `change-summary.md`：背景与目标、主要改动点、数据面影响、兼容性说明、待实现清单
   - `api-changes.md`：OpenAPI/InnerAPI 字段变更、请求/响应示例、默认值、校验规则
   - `design-changes.md`：数据模型变更、核心代码改动点、配置映射关系
3. 如已有同主题目录，则更新其中的文档，不要重复创建。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 2. 更新 open_api 接口文档

如果改动涉及 OpenAPI 接口字段，必须同步更新 `docs/zh_cn/open_api/`（这是接口契约的唯一权威来源）：

1. 找到对应模块文档（`global/*.md`、`product/*.md`），按既有格式更新：
   - 基本信息表（含义/端点/版本/method）
   - 输入参数表（参数名/类型/参数含义/必填/补充描述/**合法性条件**）
   - 数据模型子表、约束、执行逻辑、返回数据、成功返回示例
2. 新增字段必须说明：类型、必填性、默认值、**合法性条件**；合法性条件优先引用 `README.md` 「公共参数类型」中的类型定义（UserName/Password/ProductName/PoolName/DomainName/Hostname 等），必要时在公共参数类型中新增类型。
3. 修改字段要说明前后行为差异。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 3. 更新 inner_api 接口文档

如果改动涉及 InnerAPI 导出（`/inner-api/v1/configs/...`），必须同步更新 `docs/zh_cn/inner_api/`：

1. 对应模块文档（server-data-conf/gslb/cluster-table/server-cert-conf/extra-files）的返回数据结构、字段说明、合法性条件。
2. `00-common.md`：如新增导出主题或公共参数类型，同步更新。
3. 导出结构改动要说明 OpenAPI 字段 → BFE 配置字段的映射关系。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 4. 更新 sys_design 设计文档

如果改动涉及系统设计、数据模型、存储或配置导出，需要更新 `docs/zh_cn/sys_design/`：

1. 查找现有相关文档（《总体设计文档》《接口层设计文档》《模型层设计文档》《存储层设计文档》《数据库设计文档》及 `details/` 细节文档）。
2. 在文档中新增/修改对应章节：数据模型变更（`model/*`）、表结构变更（`db_ddl.sql`）、接口层变更（参数、校验规则）、InnerAPI 导出映射、边界情况与默认值。
3. 关键机制类改动（认证授权、版本控制、导出生成等）优先落到 `details/` 独立文档，并在 `summary.md` 登记。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 5. 代码实现

1. 阅读相关源码，确认修改范围：
   - 接口层：`endpoints/openapi_v1/<domain>/`、`endpoints/innerapi_v1/<domain>/`
   - 模型层：`model/<domain>/`（ibasic/icluster_conf/iroute_conf/iprotocol/iauth/iversion_control）
   - 存储层：`storage/rdb/<domain>/`
   - 校验层：`lib/xreq/`（公共类型校验器在 `lib/xreq/validate.go` 注册）
2. 参数校验优先使用 `validate` struct tag + `lib/xreq` 已注册的公共类型校验器（`username`/`password`/`pname`/`cname`/`scname`/`tname`/`certname`/`domain`/`hostname`/`portname`/`expdate`/`hostval`）；跨字段规则（保留名、前缀、引用存在性、调度矩阵约束）在 handler/model 中显式检查。
3. 做最小改动，匹配现有代码风格：不引入未使用依赖，不修改无关逻辑。
4. **新增源码文件版权头使用 `// Copyright (c) 2026 The BFE Authors.`**。
5. 关键实现完成后先跑相关单元测试：
   ```bash
   cd api-server
   go test ./model/<相关模块>/... ./lib/xreq/... ./endpoints/<相关模块>/...
   ```

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 6. 补充单元测试

1. 校验逻辑改动：在 `lib/xreq/validate_test.go` 补充合法/非法边界用例。
2. 模型层改动：在对应 `_test.go` 用手写 callback fake storager + fake txn（`AtomExecute` 直通）补用例，覆盖业务规则（查重 555、不存在 404、级联校验）。
3. endpoints 改动：在对应包 `*_test.go` 用 httptest + `container` 单例装配 fake 管理器 + `stateful.DefaultConfig`（`SkipTokenValidate=true`）+ `middleware.MCRecovery` 包裹路由，补 HTTP 级用例。
4. 运行单元测试：
   ```bash
   cd api-server
   go test ./model/... ./lib/... ./endpoints/...
   ```

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 7. 补充集成测试用例

集成测试位于 `test/integration/tests/<module>/`，测试设计必须先调用 `api-server-integration-test-design` skill（或参考其检查清单）。

1. 按模块在对应 `_test.go` 实现用例，使用 `testutil` 设施：
   - `testutil.StartServer()` 自动编译二进制、建独立 MySQL 库、启动子进程（仅绑 127.0.0.1）
   - `testutil.UniqueName/RandomString` 保证 run 级唯一命名
   - `testutil.AssertSuccess/AssertErrCode/AssertSchema` 断言
2. 负向用例必须带"拒绝后回读零变更"断言；合法性条件每条规则至少一个负向用例。
3. 涉及响应结构时在 `tests/schema/openapi/`（或 `tests/schema/innerapi/`）补 schema 定义与断言。

### Phase 8. 运行集成测试与 schema 测试

```bash
export APISERVER_MYSQL_DSN="root@tcp(127.0.0.1:3307)/"   # 或本机 MySQL 管理 DSN（不带库名）
cd api-server/test/integration

# 指定模块
go test -v -count=1 -timeout 600s ./tests/<module>/

# 全部（含 schema）
go test -count=1 -timeout 900s ./tests/...
```

未设置 DSN 时自动探测 `root@tcp(127.0.0.1:3306)/`（无口令实例），不可达则 SKIP。本地无口令 MySQL 8.x 可用：
`mysqld --initialize-insecure --datadir=<dir>` 后 `mysqld --datadir=<dir> --port=3307 --bind-address=127.0.0.1`。

### Phase 9. 回归验证

1. 运行本次改动模块的集成测试。
2. 运行与被改动模块相关的既有集成测试（如集群相关：`./tests/cluster/`、`./tests/subcluster/`、`./tests/traffic/`、`./tests/innerapi/`、`./tests/schema/...`）。
3. 运行全部单元测试：`cd api-server && go test ./...`。
4. 如有失败，优先修复并回归至全部通过。

完成本阶段后暂停，等待用户确认后再进入下一阶段。

### Phase 10. 收尾与总结

1. 检查注释/文档是否描述旧行为，及时同步（尤其 AGENTS.md、sys_design、接口文档）。
2. 向用户汇报：改动文件清单、新增/修改的测试、验证结果、仍存在的风险或待决策点。
3. **Git 提交前必须人工确认**：说明本次提交内容（文件清单与变更摘要），取得明确同意后再执行；`git push` 默认推送到 `origin`。

## 常见陷阱

- **调度矩阵三约束**：集群创建/更新的 scheduler 必须 ①覆盖系统中**全部** BFE 集群；②每个 BFE 集群下分流权重和=100；③GSLB 导出要求每个已调度集群的矩阵都包含被查询的 BFE 集群——测试造数据时按此构造。
- **产品线名是小写专用字符集**（`pname`）：小写字母/数字/`-`/`_`，不得含 `.`；实例池名是 `{product}.`/`BFE.` 前缀 + 合法片段。
- **校验两层分布**：格式类在 `validate` tag（`lib/xreq/validate.go`），跨字段/保留名/前缀/引用存在性在 handler 或 model——写校验时先确认属于哪层。
- **PATCH 语义因资源而异**：产品线更新是"部分更新"（DAO nil-skip，省略字段保留原值），实例池更新是"全量替换"（`instances` 必填），子集群 PATCH 需携带 `name`（当前校验行为）——不要想当然。
- **集成测试断言以 docs/zh_cn/open_api 契约为唯一依据**，禁止按实现现状写断言（会把缺陷固化成"通行证"）。
- **version 参数**：InnerAPI 导出要求 14 位时间戳格式（`YYYYMMDDHHMMSS`），非法格式 422。
- **集成测试每次 StartServer 都重新 go build**，源码改动无需手动编译；但首次运行需要本机 Go 环境与 MySQL。

## 推荐命令速查

```bash
# 构建
cd api-server && go build ./...

# 单元测试（全部）
cd api-server && go test ./...

# 指定模块单元测试
go test ./model/icluster_conf/... ./lib/xreq/... ./endpoints/openapi_v1/product_cluster/...

# 集成测试（指定模块）
cd api-server/test/integration
go test -v -count=1 -timeout 600s ./tests/cluster/

# Schema 测试
go test -v -count=1 -timeout 600s ./tests/schema/...
```
