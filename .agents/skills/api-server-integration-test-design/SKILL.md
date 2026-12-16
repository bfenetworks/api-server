---
name: api-server-integration-test-design
description: 在 api-server 仓库编写、补全或评审集成测试例时使用。基于接口契约（docs/zh_cn/open_api）与真实 MySQL 集成测试实践，提供测试例设计检查清单与反面模式清单，帮助把参数校验、事务一致性与导出正确性方面的缺陷拦截在开发阶段。
---

# api-server 集成测试例设计方法论

本 Skill 是 `api-server-rd-workflow` Phase 7/8（集成测试设计与实现）的配套检查清单。核心命题：**缺陷漏测的根因不是"没写测试"，而是测试存在系统性盲区**——只测合法路径、只断言"提交的字段生效"、断言依据实现而非合同。

## 触发语

- "帮我给 `<模块>` 补/写集成测试"
- "为这个功能设计集成测试用例"
- "评审一下这批集成测试用例是否足够"
- rd-workflow Phase 7 设计测试场景时逐条过本清单

## 使用原则

1. **断言以合同为唯一依据**：写用例前先读 `docs/zh_cn/open_api/`（与 `docs/zh_cn/inner_api/`）对应接口定义，特别是「合法性条件」列与 `README.md` 「公共参数类型」。实现与合同矛盾时，先停下来确认"修代码还是修合同"，**绝不按实现现状写断言**。
2. **每个 4xx 用例都要带"回读零变更"断言**。
3. 每个 PATCH 用例都要弄清该资源的更新语义（全量替换 vs 部分更新，见检查项 1），并据此断言未提交字段的行为。

## 核心检查项（缺陷家族）

### 1. 更新语义矩阵：全量替换 vs 部分更新 vs "PATCH 需携带"

- api-server 各资源更新语义不一致，必须逐资源按合同确认：
  - **产品线 PATCH = 部分更新**（DAO nil-skip）：创建时设置全部联系字段 → PATCH 只提交 description → GET 断言**未提交的 mail_list/phone_list/contact_person_list 保持原值**。
  - **实例池 PATCH = 全量替换**：`instances` 必填（min=1），整体替换实例列表，断言未提交的实例消失。
  - **子集群 PATCH 需携带 `name`**（当前校验对省略也报 422）——这本身是历史遗留行为，用例按现状断言并在合同中标注。
- "省略 vs 显式空"对照：对支持清空的字段，显式传空值应清空，语义以合同为准。

### 2. 4xx 拒绝路径的「回读零变更」断言

- 每个负向用例（422/404/500/555）在断言拒绝后，必须 GET 读回被操作资源，断言与操作前一致。
- 能拦截两类缺陷：校验放错层（先写库后校验）与事务失效。此类行为 fake storager 单测结构性够不着，只能靠真实进程的集成测试。
- 典型场景：集群挂载已挂载子集群（500）、证书删除默认证书（500）、删除被引用实例池。

### 3. 非法值/边界值矩阵 + 错误归因（合法性条件逐条覆盖）

- `README.md` 「公共参数类型」中的每条规则至少一个负向用例：
  - 名称类：字符集白名单（大写/空格/斜杠）、首尾字符（`.`/`-`/`_`）、长度边界（0/1/2/64/65）。
  - 密码：7/8/72/73 字节边界、含空白、等于用户名及其逆序。
  - 域名：非法标签（`-bad`/`bad-`/空标签）、二级通配 `*.*.com`、长度边界。
  - 主机名：单字符标签（系统要求标签≥2）、IP 格式。
  - 端口：0/1/65535/65536；端口名字符集。
  - 证书：非 PEM 内容、证书与私钥不匹配、`expired_date` 非法格式。
  - 调度权重：<0、>100、单 BFE 集群和不等于 100。
- 断言错误码（422/受控 4xx/500）且错误消息可归因。
- **防泄漏断言**：被拒绝的配置不得出现在 InnerAPI 导出产物中（如非法 scheduler 不得进入 gslb.data）。
- 字符集校验收紧时，必须同时补真实使用模式的正向用例（如带 `-` 的合法名称）。

### 4. 跨对象引用存在性与引用完整性（双向）

- 正向：携带不存在的产品线/实例池/子集群/集群 → 4xx（产品线不存在经 ProductProbe 为 422）。
- 反向（悬空引用）：子集群挂载到集群后，删除该子集群应失败；实例池被子集群引用时删除应失败；域名被条件表达式引用时删除应失败（510）。
- 变更传播：修改实例池实例后，InnerAPI `cluster_table.data` 的 BackendConf（Name/Addr/Port/Weight）随之变化；修改调度矩阵后 `gslb.data` 权重收敛。

### 5. 调度矩阵三约束（api-server 特有高频陷阱）

- 集群创建/更新的 scheduler 必须覆盖系统中**全部** BFE 集群（少一个即 422 "Want All BFE Cluster Exist"）——测试造多个 BFE 集群时注意全量覆盖。
- 每个 BFE 集群下全部分流目标（含 `GSLB_BLACKHOLE`）权重之和必须=100。
- `gslb` 导出要求每个**已调度**集群的矩阵都包含被查询的 BFE 集群，否则 422——跨用例共享环境时注意用例间 BFE 集群的累积。

### 6. InnerAPI 导出/版本控制断言

- 每个导出接口（server_data_conf/cluster_table/gslb/server_cert_conf）至少断言：成功 200、顶层结构字段（Version/HostTable/RouteTable/ClusterConf 等）存在且类型正确（schema 测试）。
- **版本增量语义**：首次拉取返回完整 Data 与 14 位版本号；以该版本号再拉取 → 200 且无 Data；非法版本号格式 → 422。
- 导出内容映射：基础规则中 `GO_TO_ADVANCED_RULES` 导出为 `ADVANCED_MODE`；`GSLB_BLACKHOLE`/`ADVANCED_MODE` 保留集群不导出集群配置/后端；证书路径带 `tls_conf_{version}/` 前缀；gslb Hostname 固定 `gslb.manual.com`。
- extra_files：成功返回原始字节（application/octet-stream，非 JSON 包装）；文件名含 `..`/路径分隔符 → 422；不存在 → 404。

### 7. 认证授权断言

- 登录成功返回 session_key；错误密码 401；销毁 session key 后原 key 再认证 401。
- 重置密码后旧密码失效；新密码违反契约（过短/含空白/等于用户名或逆序）→ 422。
- 保留名：创建用户 `admin`/`root`/`system`、创建 Token `admin`/`system`/`default` → 422。
- Scope 矩阵：`Support` scope 仅导出类接口放行，管理接口 402；非管理员访问未授权产品线资源 402（Feature Access Deny / Product Access Deny）。注：集成测试以 `SkipTokenValidate=true` 运行，402 路径由仓库内单测覆盖（`model/iauth/authorization_test.go`）。

### 8. 并发与多实例协调（已知盲区，按需落盘）

- 当前集成测试为串行真实进程模式；对唯一键冲突（同名并发创建）、版本号生成等并发正确性，如需要以 `//go:build mysql` 标签落盘用例，CI 或手工用 MySQL 运行。

### 9. 合同一致性核对（防测试固化缺陷）

- 发现实现与合同矛盾时：先确认是修代码还是修合同，再写/改用例；合同修订后要用用例锁定新语义、删除旧语义用例。
- 本仓库已有先例：子集群 PATCH 需携带 `name`、证书非法内容返回 500（而非 422）、非法表达式校验返回 500 并带 VerifyResult——均在文档与用例中显式标注。

## 反面模式清单（写/评用例时逐项自检）

| # | 反面模式 | 在本仓库的后果 |
|---|---------|--------------|
| 1 | 只测合法路径闭环，无负向用例 | 宽松校验（如旧版长度≥1）长期不暴露 |
| 2 | 负向用例只断言 4xx，不回读 | 校验放错层/事务失效被漏掉 |
| 3 | 不区分全量替换与部分更新语义 | 产品线/实例池 PATCH 语义误断言 |
| 4 | 断言依据实现现状而非合同 | 缺陷被固化成"通行证"，合同失去意义 |
| 5 | 造数据时不遵守调度矩阵三约束 | 用例间隐式依赖，单个通过、整套失败 |
| 6 | InnerAPI 导出只测 200，不测结构与版本语义 | 导出字段缺失/版本不递增漏测 |
| 7 | 忽略错误码语义 | 该 422 的返回 500（或反之）被当作通过 |
| 8 | 用例间资源共享不隔离（同服务器同库） | BFE 集群/产品累积导致后续用例 422 |

## 用例编写约定（对齐 test/integration 现状）

- 资源命名：`testutil.UniqueName("前缀")`（前缀 + 6 位随机串），run 级唯一，避免并发/重跑污染。
- 断言：`testutil.AssertSuccess`（ErrNum=200）、`AssertErrCode`、`AssertDataFieldEquals`、`AssertListLen`、`AssertSchema`。
- 流程：写用例前先核对合同（docs/zh_cn/open_api 对应模块 + 公共参数类型）；实现于 `test/integration/tests/<module>/`。
- 涉及 OpenAPI 响应结构时在 `tests/schema/openapi/schema.go` 补 schema；涉及 InnerAPI 导出结构时在 `tests/schema/innerapi/schema.go` 补断言。
- 每个测试包 `main_test.go` 统一模式：`testutil.MySQLAvailable()` 门控 → `testutil.StartServer()` → `m.Run()` → `sm.Shutdown()`。
- 命令：
  ```bash
  export APISERVER_MYSQL_DSN="root@tcp(127.0.0.1:3307)/"
  cd api-server/test/integration
  go test -v -count=1 -timeout 600s ./tests/<module>/
  ```
- `testutil.StartServer()` 每次重新 `go build` 主项目二进制（增量编译），源码改动无需手动编译。
