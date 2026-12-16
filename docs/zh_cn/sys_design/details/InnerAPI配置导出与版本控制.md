# InnerAPI 配置导出与版本控制

## 1. 概述

InnerAPI（`/inner-api/v1`）面向 Conf Agent / BFE 数据面，将控制面配置导出为 BFE 可直接加载的配置文件格式。核心机制：

- **内容寻址的版本号**：版本号不随时间无条件递增，而是与导出内容绑定——内容变化才产生新版本；
- **按主题独立版本**：每类配置（主题 topic）独立维护版本序列；
- **增量同步**：调用方携带上次版本号，未变化则不返回 `Data`。

## 2. 导出主题

| 主题（topic） | 端点 | 生成器 | 导出数据结构 |
| - | - | - | --- |
| `route_rule` | GET `/configs/tls_conf/server_data_conf` | `RouteRuleManager.exportRouteRule` | `RouteRuleExportData{Version, HostTable, RouteTable, ClusterConf}` |
| `cluster_table` | GET `/configs/gslb_data/cluster_table` | `ClusterManager.clusterTableConfGenerator` | `ClusterTableConf{Version, Config}` |
| `gslb.{bfe_cluster}` | GET `/configs/gslb_data/gslb?bfe_cluster=` | `ClusterManager.gslbConfGenerator` | `GSLBConf{Version, Hostname, Ts, Clusters}` |
| `certificate` | GET `/configs/protocol/server_cert_conf` | `CertificateManager.certificateGenerator` | `ServerCertConf{Version, Config}` |
| （无版本控制） | GET `/configs/extra_files/{file_name}` | `ExtraFileManager.FetchExtraFile` | 原始字节流 |

gslb 按 BFE 集群拆分主题：不同 `bfe_cluster` 各自独立计算版本，互不影响。

## 3. 版本控制流程

### 3.1 核心组件

`model/iversion_control`：

```go
type ExportData struct {
    Topic              string           // 配置主题
    DataWithoutVersion VersionValuable  // 导出数据（可先以零版本填充）
    version            string           // 计算出的版本号
    DataSignWithoutVersion string       // 内容 MD5 签名
}

func Sign(data interface{}) (string, error) // json.Marshal 后取 MD5
```

`VersionControlManager.ExportConfig(ctx, topic, generator)` 是统一入口。

### 3.2 单次导出的完整流程

```
ExportXxx(ctx, lastVersion)
   │
   ▼
ExportConfig(topic, generator)
   │ ① generator(ctx) 生成导出数据（ZeroVersion 占位）
   │ ② Sign()：导出数据 JSON 序列化 → MD5 内容签名
   │ ③ UpsertConfigLastExportedVersion：
   │      查 config_versions 中该 topic 最新一条记录
   │      ├─ 签名相同 → 复用其版本号
   │      └─ 签名不同 → CalculateVersion() 生成新版本号
   │                    （当前时间格式 YYYYMMDDHHMMSS）并插入记录
   │ ④ UpdateVersion(version)：将版本号回填到导出数据各层
   ▼
版本号 == lastVersion？
   ├─ 是 → 返回 nil → InnerAPI 响应不携带 Data（增量同步命中）
   └─ 否 → 返回导出数据 → 响应携带完整 Data
```

### 3.3 版本号规则

- 格式：`YYYYMMDDHHMMSS`（如 `20211201120000`）；零版本为 `00010101000000`；
- 单调性：由内容签名驱动而非时间，同一内容多次导出版本号不变；内容频繁变化时同一秒内多次导出的版本号可能相同（时间戳精度为秒），调用方以「版本号不同即视为变化」为准；
- 持久化：`config_versions(name, data_sign, version)`，每次内容变化追加一条记录，历史版本可追溯。

### 3.4 调用方（Conf Agent）同步语义

1. 首次拉取：不带 `version`，返回完整配置，记录响应中的 `Version`；
2. 后续轮询：携带 `version=<上次Version>`；配置未变化时响应无 `Data`，不触发 BFE 热加载；
3. 配置变化：返回新配置与新版本号，Conf Agent 拉取对应文件并触发 BFE 热加载。

## 4. 各主题生成逻辑要点

### 4.1 route_rule（server_data_conf）

- 数据来源：domains、clusters（含系统追加的 `ADVANCED_MODE` 保留集群）、route_rules、products 四路汇总；
- `HostTable`：域名按产品线归入 host-tag；`DefaultProduct` 固定 `bfe`；
- `RouteTable`：基础规则导出 `Hostname/Path/ClusterName`；高级规则导出 `Cond/ClusterName`；基础规则中的 `GO_TO_ADVANCED_RULES` 翻译为数据面保留集群名 `ADVANCED_MODE`；
- `ClusterConf`：由集群基本配置生成 BFE `cluster_conf` 结构（BackendConf/CheckConf/GslbBasic/ClusterBasic）；跳过 `GSLB_BLACKHOLE`、`ADVANCED_MODE` 系统保留集群。

### 4.2 cluster_table（cluster_table.data）

- 遍历全部集群 → 子集群 → 实例池实例，生成 `{cluster: {sub_cluster: [{Name, Addr, Port, Weight}]}}`；
- `Port` 取实例 ports 中名为 `Default` 的端口；
- 实例池为空（无实例）的子集群不导出。

### 4.3 gslb.{bfe_cluster}（gslb.data）

- 遍历全部调度非空的集群，取该集群调度矩阵中 `bfe_cluster` 对应的子集群权重行；
- 任一非空调度集群缺少该 BFE 集群的配置 → 返回 422 参数错误（`BFECluster %s Not Exist`）；
- `Hostname` 固定 `gslb.manual.com`（手工调度模式），`Ts` 与版本号一致；
- 集群粒度权重矩阵原样导出（含 `GSLB_BLACKHOLE` 黑洞分流项）。

### 4.4 certificate（server_cert_conf）

- 遍历全部证书生成 `Config.CertConf`；`is_default` 的证书名填入 `Config.Default`；
- `ServerCertFile`/`ServerKeyFile` 路径在导出时按 `tls_conf_{version}/` 前缀重写，指向该版本对应的证书文件快照（证书文件实体由 Conf Agent 侧版本化拉取）；
- `OcspResponseFile` 固定为空串。

### 4.5 extra_files（例外）

- 无版本控制、无 `version` 参数；
- 按文件名直接返回文件字节（`Content-Type: application/octet-stream`），成功响应不走 JSON 包装；
- 文件不存在返回 404。

## 5. 鉴权

全部导出端点要求 `ActionExport` 权限（对应 scope2permission 中 `Support` scope 的五个导出 Feature）。未授权返回 402。

## 6. 设计取舍

- **内容签名驱动版本**：避免「无变化也产生新版本」导致 Conf Agent 无意义热加载；代价是 `config_versions` 表随变更次数线性增长（历史可追溯，可按需归档清理）；
- **导出复用 BFE 结构体**：直接内嵌 `bfenetworks/bfe` 的 config 类型，从结构上保证与数据面格式一致；
- **导出是实时计算**：每次请求都重新生成配置并比对签名，未做缓存；配置规模较大时导出是主要计算开销，当前规模下可接受。
