# api-server 集成测试

`test/integration/` 是 `api-server` 的本地集成测试套件，参考 `ai-gateway-api/test/integration` 的结构搭建：编译真实二进制、以子进程启动、连接本地 MySQL，通过 HTTP 接口完成全链路测试。

## 目录结构

```
test/integration/
├── go.mod / go.sum     # 独立 Go module（replace 指向主项目）
├── README.md
├── testutil/           # 测试工具包
│   ├── server.go       # 编译二进制、建库（api_server_it_*）、启动/关闭服务器
│   ├── client.go       # HTTP 客户端与统一响应结构
│   ├── assert.go       # 断言函数
│   └── fixture.go      # 唯一名、随机串、自签名证书生成
└── tests/              # 按模块组织的测试用例
    ├── product/        # 产品线 CRUD、查重、内置产品线保护
    ├── bfe_cluster/    # BFE 集群生命周期
    ├── pool/           # BFE 实例池 + 产品线实例池
    ├── domain/         # 域名生命周期、泛域名覆盖
    ├── subcluster/     # 子集群生命周期
    ├── cluster/        # 集群创建/更新/挂载/删除
    ├── traffic/        # 流量调度获取与设置
    ├── route/          # 转发规则整体更新、表达式校验
    ├── certificate/    # 证书生命周期、默认证书唯一性
    ├── auth/           # 用户/SessionKey/Token 全生命周期
    ├── innerapi/       # server_data_conf/cluster_table/gslb/extra_files 导出
    └── schema/         # 接口契约 schema 校验
        ├── openapi/    # OpenAPI v1 各资源返回结构（字段存在性/类型/枚举）
        └── innerapi/   # InnerAPI 导出配置顶层结构
```

## Schema 集成测试

`tests/schema/` 按 `docs/zh_cn/open_api` 与 `docs/zh_cn/inner_api` 的定义严格校验接口返回结构：

```bash
go test -v -count=1 -timeout 600s ./tests/schema/...
```

- `schema/openapi/schema.go`：产品线、BFE集群、实例池、域名使用情况、子集群、集群（含 basic/sticky_sessions/passive_health_check 嵌套结构）、调度矩阵、转发规则、证书、用户/会话/Token 的 `ObjectSchema` 定义；
- `schema/innerapi/schema.go`：`server_data_conf`（HostTable/RouteTable/ClusterConf）、`cluster_table.data`、`gslb.data`、`server_cert_conf` 的导出结构；
- 通用校验器在 `testutil/schema.go`（`AssertSchema` / `AssertListSchema`，支持必填/可选字段、嵌套对象、数组元素、枚举）。

## 环境要求

| 项目 | 要求 |
| - | - |
| Go | 1.22+ |
| MySQL | 本地可达即可（测试自动建库 `api_server_it_*` 并用毕删除） |

MySQL 管理 DSN 通过环境变量 `APISERVER_MYSQL_DSN` 指定（不带库名），例如：

```bash
# 无口令 root
export APISERVER_MYSQL_DSN="root@tcp(127.0.0.1:3306)/"
# 或带口令
export APISERVER_MYSQL_DSN="root:yourpass@tcp(127.0.0.1:3306)/"
```

未设置时默认探测 `root@tcp(127.0.0.1:3306)/`（无口令实例）；不可达时全部用例自动 SKIP（退出码 0）。

> 本机 MySQL 8.4（root 有口令，见 `D:\workspaces\ai-gateway-route\environment\mysql-installation.md`）时，
> 可另起一个无口令的专用实例（不触碰已有数据）：
>
> ```bash
> mysqld --initialize-insecure --basedir="C:/Program Files/MySQL/MySQL Server 8.4" --datadir=<dir>
> mysqld --basedir="C:/Program Files/MySQL/MySQL Server 8.4" --datadir=<dir> --port=3307 --bind-address=127.0.0.1
> export APISERVER_MYSQL_DSN="root@tcp(127.0.0.1:3307)/"
> ```

## 运行

```bash
cd api-server/test/integration

# 全部模块
go test -count=1 -timeout 900s ./tests/...

# 指定模块
go test -v -count=1 -timeout 600s ./tests/cluster/

# 单个用例
go test -v -run TestProductLifecycle ./tests/product/
```

## 工作机制

1. `testutil.StartServer()`：
   - 用管理员 DSN 连接 MySQL，创建独立数据库 `api_server_it_<rand>`；
   - 执行 `db_ddl.sql` 初始化表结构（脚本内自建 `open_bfe` 库的语句会被剥离，表建于测试库）；
   - `go build` 编译 api-server 二进制到临时目录；
   - 生成测试配置（随机端口、`BindAddress=127.0.0.1`、`SkipTokenValidate=true`、指向测试库）并启动子进程；
   - 轮询 `/open-api/v1/meta` 等待就绪。
2. 测试通过 `testutil.Client` 调用 OpenAPI/InnerAPI，用 `testutil.AssertXxx` 断言统一响应结构（`ErrNum`/`ErrMsg`/`Data`）。
3. `sm.Shutdown()` 杀掉进程并 `DROP DATABASE` 清理。

每个测试包独立建库、独立端口，可并发运行；服务器仅绑定 127.0.0.1，不触发防火墙拦截。

## 注意事项

- **鉴权负向用例的已知限制**：集成测试以 `SkipTokenValidate=true` 运行（所有请求视为 System 管理员），因此 Feature/产品线级的 402 授权拒绝路径无法用本套件覆盖，需以仓库内单测（`endpoints/openapi_v1/*`、`model/iauth`）保障。

- 测试用例揭示了若干与文档描述不同的真实行为，用例按实际行为断言：
  - 集群创建必须显式提供 `scheduler`，且权重和为 100、覆盖系统中全部 BFE 集群；
  - 子集群更新（PATCH）需携带 `name` 字段（当前校验对未填指针也生效）；
  - 非法证书内容返回 500（而非 422）；非法条件表达式校验失败返回 500 并携带 `VerifyResult`；
  - 产品线可选列表字段在 MySQL 严格模式下无默认值，创建时建议携带完整联系信息。
- 主项目源码变更后无需手动重新编译，每次 `StartServer` 都会重新 `go build`（增量编译，秒级）。
