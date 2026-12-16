# server_data_conf 接口

## 1. 接口信息

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 导出 BFE 路由/域名/集群综合配置 | 供 BFE `tls_conf/server_data_conf` 使用，包含 HostTable、RouteTable、ClusterConf 三部分 |
| 端点 | /configs/tls_conf/server_data_conf | - |
| Method | GET | - |
| 鉴权 | `FeatureRoute + ActionExport` | 需要具有导出（Support）scope |

## 2. 请求参数

**Query 参数**

| 参数名 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| version | string | 否 | 上次返回的版本号，用于增量同步 | 可选；格式 `YYYYMMDDHHMMSS`；未传或为空按首次拉取（全量）；与服务端当前版本一致时不返回 `Data`；其余情况返回全量配置（服务端不校验版本号存在性） |

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/tls_conf/server_data_conf?version=00010101000000" \
  -H "Authorization: Token TOKEN_STRING"
```

## 3. 返回数据结构

### 3.1 顶层结构

与 BFE 动态配置文件 `server_data_conf` 格式保持一致：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "Version": "20211201120000",
        "HostTable": {
            "Version": "20211201120000",
            "DefaultProduct": "bfe",
            "Hosts": {
                "host-tag-1": ["static.bfe-networks.com"]
            },
            "HostTags": {
                "product-demo": ["host-tag-1"]
            }
        },
        "RouteTable": {
            "Version": "20211201120000",
            "BasicRule": {
                "product-demo": [
                    {
                        "Hostname": ["static.bfe-networks.com"],
                        "Path": ["/aaa", "/abc"],
                        "ClusterName": "cluster-demo"
                    }
                ]
            },
            "ProductRule": {
                "product-demo": [
                    {
                        "Cond": "req_host_in(\"b.com\")",
                        "ClusterName": "cluster-demo"
                    },
                    {
                        "Cond": "default_t()",
                        "ClusterName": "cluster-default"
                    }
                ]
            }
        },
        "ClusterConf": {
            "Version": "20211201120000",
            "Config": {
                "cluster-demo": {
                    "BackendConf": {
                        "Protocol": "http",
                        "TimeoutConnSrv": 50000,
                        "TimeoutResponseHeader": 50000,
                        "MaxIdleConnsPerHost": 0
                    },
                    "CheckConf": {
                        "Schem": "http",
                        "Uri": "/index.html",
                        "Host": "news.bfe-networks.com",
                        "StatusCode": 200,
                        "FailNum": 10,
                        "CheckInterval": 1000
                    },
                    "GslbBasic": {
                        "CrossRetry": 0,
                        "RetryMax": 2,
                        "HashConf": {
                            "HashStrategy": 1,
                            "HashHeader": "Cookie:USERID",
                            "SessionSticky": true
                        },
                        "BalanceMode": "WRR"
                    },
                    "ClusterBasic": {
                        "TimeoutReadClient": 30000,
                        "TimeoutWriteClient": 60000,
                        "TimeoutReadClientAgain": 30000
                    }
                }
            }
        }
    }
}
```

**字段说明**

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，格式`YYYYMMDDHHMMSS` |
| HostTable | object | 域名路由表，见3.2 |
| RouteTable | object | 转发规则表，见3.3 |
| ClusterConf | object | 集群配置，见3.4 |

### 3.2 HostTable 结构

```json
{
    "Version": "20211201120000",
    "DefaultProduct": "bfe",
    "Hosts": {
        "host-tag-1": ["static.bfe-networks.com"]
    },
    "HostTags": {
        "product-demo": ["host-tag-1"]
    }
}
```

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，与顶层Version一致 |
| DefaultProduct | string | 缺省产品线，固定为`bfe` |
| Hosts | object | host-tag到域名列表的映射；每个域名按产品线归入一个host-tag |
| HostTags | object | 产品线到host-tag列表的映射 |

### 3.3 RouteTable 结构

```json
{
    "Version": "20211201120000",
    "BasicRule": {
        "product-demo": [
            {
                "Hostname": ["static.bfe-networks.com"],
                "Path": ["/aaa", "/abc"],
                "ClusterName": "cluster-demo"
            }
        ]
    },
    "ProductRule": {
        "product-demo": [
            {
                "Cond": "req_host_in(\"b.com\")",
                "ClusterName": "cluster-demo"
            }
        ]
    }
}
```

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，与顶层Version一致 |
| BasicRule | object | 基础转发表：产品线到基础规则列表的映射；按域名+Path匹配，规则顺序与匹配无关 |
| BasicRule[].Hostname | []string | 规则匹配的域名列表 |
| BasicRule[].Path | []string | 规则匹配的Path列表 |
| BasicRule[].ClusterName | string | 目标集群；基础规则中配置的`GO_TO_ADVANCED_RULES`导出为`ADVANCED_MODE`，表示跳转到高级转发表继续匹配 |
| ProductRule | object | 高级转发表：产品线到高级规则列表的映射；按列表顺序线性匹配 |
| ProductRule[].Cond | string | BFE条件表达式 |
| ProductRule[].ClusterName | string | 目标集群名 |

### 3.4 ClusterConf 结构

```json
{
    "Version": "20211201120000",
    "Config": {
        "cluster-demo": {
            "BackendConf": {
                "Protocol": "http",
                "TimeoutConnSrv": 50000,
                "TimeoutResponseHeader": 50000,
                "MaxIdleConnsPerHost": 0
            },
            "CheckConf": {
                "Schem": "http",
                "Uri": "/index.html",
                "Host": "news.bfe-networks.com",
                "StatusCode": 200,
                "FailNum": 10,
                "CheckInterval": 1000
            },
            "GslbBasic": {
                "CrossRetry": 0,
                "RetryMax": 2,
                "HashConf": {
                    "HashStrategy": 1,
                    "HashHeader": "Cookie:USERID",
                    "SessionSticky": true
                },
                "BalanceMode": "WRR"
            },
            "ClusterBasic": {
                "TimeoutReadClient": 30000,
                "TimeoutWriteClient": 60000,
                "TimeoutReadClientAgain": 30000
            }
        }
    }
}
```

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，与顶层Version一致 |
| Config | object | 集群名到集群配置的映射；由产品线的集群配置生成，完整字段语义见 BFE `cluster_conf` 配置说明 |
| Config[].BackendConf | object | 后端连接配置：协议固定`http`；超时取自集群的`basic.timeouts`；空闲连接数取自`basic.connection.max_idle_conn_per_rs` |
| Config[].CheckConf | object | 健康检查配置，取自集群的`passive_health_check` |
| Config[].GslbBasic | object | GSLB相关配置：重试次数取自`basic.retries`；会话保持取自`sticky_sessions`；均衡模式固定`WRR` |
| Config[].ClusterBasic | object | 与客户端相关的超时配置，取自集群的`basic.timeouts` |

说明：`ADVANCED_MODE`（对应OpenAPI中的`GO_TO_ADVANCED_RULES`）为系统保留集群名，不导出集群配置。

## 4. 配置未变化返回示例

```json
{
    "ErrNum": 200,
    "ErrMsg": "success"
}
```

说明：配置未变化时，响应不携带`Data`字段（视为null）。

---
