# cluster_table 接口

## 1. 接口信息

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 导出集群后端实例表 | 供 BFE `cluster_table.data` 使用，返回各集群/子集群下的后端实例列表 |
| 端点 | /configs/gslb_data/cluster_table | - |
| Method | GET | - |
| 鉴权 | `FeatureRoute + ActionExport` | 需要具有导出（Support）scope |

## 2. 请求参数

**Query 参数**

| 参数名 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| version | string | 否 | 上次返回的版本号，用于增量同步 | 可选；格式 `YYYYMMDDHHMMSS`；未传或为空按首次拉取（全量）；与服务端当前版本一致时不返回 `Data`；其余情况返回全量配置（服务端不校验版本号存在性） |

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/gslb_data/cluster_table?version=00010101000000" \
  -H "Authorization: Token TOKEN_STRING"
```

## 3. 返回数据结构

与 BFE 动态配置文件 `cluster_table.data` 格式保持一致：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "Version": "20211201120000",
        "Config": {
            "cluster-demo": {
                "sub_cluster_1": [
                    {
                        "Name": "hostname1",
                        "Addr": "10.70.29.3",
                        "Port": 80,
                        "Weight": 1
                    }
                ]
            }
        }
    }
}
```

**字段说明**

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，格式`YYYYMMDDHHMMSS` |
| Config | object | 集群名到子集群后端表的映射，key为产品线集群名称 |

**Config 结构**

| 字段 | 类型 | 说明 |
| - | - | - |
| Config.{cluster_name} | object | 子集群名到后端实例列表的映射 |
| Config.{cluster_name}.{sub_cluster_name} | []object | 后端实例列表，元素类型见下表 |

**后端实例（BackendConf）结构**

| 字段 | 类型 | 说明 |
| - | - | - |
| Name | string | 实例主机名 |
| Addr | string | 实例IP地址 |
| Port | int | 实例端口，取实例`ports`中名为`Default`的端口 |
| Weight | int | 实例权重，取值0-100 |

说明：

- 后端实例来自子集群关联的实例池；实例池为空（未配置实例）的子集群不导出。
- `GSLB_BLACKHOLE`为系统保留集群名，不导出后端实例。

## 4. 配置未变化返回示例

```json
{
    "ErrNum": 200,
    "ErrMsg": "success"
}
```

说明：配置未变化时，响应不携带`Data`字段（视为null）。

---
