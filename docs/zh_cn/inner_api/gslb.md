# gslb 接口

## 1. 接口信息

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 导出 GSLB 调度配置 | 供 BFE `gslb.data` 使用，按指定 BFE 集群返回各集群到子集群的调度权重 |
| 端点 | /configs/gslb_data/gslb | - |
| Method | GET | - |
| 鉴权 | `FeatureRoute + ActionExport` | 需要具有导出（Support）scope |

## 2. 请求参数

**Query 参数**

| 参数名 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| version | string | 否 | 上次返回的版本号，用于增量同步 | 可选；格式 `YYYYMMDDHHMMSS`；未传或为空按首次拉取（全量）；与服务端当前版本一致时不返回 `Data`；其余情况返回全量配置（服务端不校验版本号存在性） |
| bfe_cluster | string | 是 | 指定 BFE 集群名称 | 必填；类型为 [ClusterName](../open_api/README.md#5-集群名称clustername)；必须引用已存在的BFE集群；任一已调度产品线集群的调度矩阵未包含该BFE集群时返回422 |

说明：每个BFE集群独立维护版本号（配置主题为`gslb.{bfe_cluster}`），不同BFE集群须分别拉取。

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/gslb_data/gslb?version=00010101000000&bfe_cluster=bfe-cluster1.sk" \
  -H "Authorization: Token TOKEN_STRING"
```

## 3. 返回数据结构

与 BFE 动态配置文件 `gslb.data` 格式保持一致：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "Version": "20211201120000",
        "Hostname": "gslb.manual.com",
        "Ts": "20211201120000",
        "Clusters": {
            "cluster-demo": {
                "sub_cluster_1": 100,
                "sub_cluster_2": 0,
                "GSLB_BLACKHOLE": 0
            }
        }
    }
}
```

**字段说明**

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，格式`YYYYMMDDHHMMSS` |
| Hostname | string | GSLB调度器域名，固定为`gslb.manual.com` |
| Ts | string | 时间戳，与Version一致 |
| Clusters | object | 集群调度配置，key为产品线集群名称 |

**Clusters 结构**

```json
{
    "Clusters": {
        "cluster-demo": {
            "sub_cluster_1": 100,
            "sub_cluster_2": 0,
            "GSLB_BLACKHOLE": 0
        }
    }
}
```

| 字段 | 类型 | 说明 |
| - | - | - |
| cluster-demo | object | 集群内各子集群的调度权重，key为子集群名 |
| cluster-demo.sub_cluster_1 | int | 子集群调度权重，取值0-100；同一集群下各子集群及`GSLB_BLACKHOLE`的权重之和必须为100 |
| cluster-demo.GSLB_BLACKHOLE | int | 黑洞分流权重，用于强制摘除流量 |

说明：

- 仅导出调度配置非空（已设置scheduler）的产品线集群。
- 各权重值与OpenAPI [内网调度](../open_api/product/traffic.md)中该BFE集群下的分流配置一致。

## 4. 配置未变化返回示例

```json
{
    "ErrNum": 200,
    "ErrMsg": "success"
}
```

说明：配置未变化时，响应不携带`Data`字段（视为null）。

---
