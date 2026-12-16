# 集群

## 1. 数据模型

```json
{
    "name": "news_static",
    "description": "新闻静态页面集群",
    "basic": {
        "connection": {
            "max_idle_conn_per_rs": 0,
            "cancel_on_client_close": false
        },
        "retries": {
            "max_retry_in_subcluster": 2,
            "max_retry_cross_subcluster": 0
        },
        "buffers": {
            "req_write_buffer_size": 512
        },
        "timeouts": {
            "timeout_conn_serv": 50000,
            "timeout_response_header": 50000,
            "timeout_readbody_client": 30000,
            "timeout_read_client_again": 30000,
            "timeout_write_client": 60000
        }
    },
    "sticky_sessions": {
        "session_sticky_type": "INSTANCE",
        "hash_strategy": "CLIENT_ID_ONLY",
        "hash_header": "Cookie:USERID"
    },
    "sub_clusters": [
        "sub_cluster_1",
        "sub_cluster_2"
    ],
    "scheduler": {
        "bfe-cluster1.sk": {
            "sub_cluster_1": 100,
            "sub_cluster_2": 0
        }
    },
    "passive_health_check": {
        "interval": 1000,
        "failnum": 10,
        "host": "news.bfe-networks.com",
        "uri": "/index.html",
        "statuscode": 200
    }
}
```

**字段说明**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `name` | string | Y | 集群名 | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername) |
| `description` | string | N | 集群描述信息 | 可选；类型为 [Description](../README.md#12-描述description) |
| `basic` | object | Y | 基本参数 | 必填；类型见[Basic](#basic) |
| `sticky_sessions` | object | Y | 会话保持 | 必填；类型见[StickySessions](#stickysessions) |
| `sub_clusters` | []string | Y | 集群中挂载的子集群 | 必填；至少1个元素；元素类型为 [SubClusterName](../README.md#8-子集群名称subclustername)；子集群必须已就绪（ready=true）且未被其他集群挂载 |
| `scheduler` | object | Y | 流量调度配置 | 必填；须覆盖系统中全部BFE集群；每个BFE集群的分流目标比例之和必须为100（见 [Weight](../README.md#13-调度权重weight)）；具体说明见[内网调度](traffic.md) |
| `passive_health_check` | object | Y | 被动健康检查 | 必填；类型见[PassiveHealthCheck](#passivehealthcheck) |

**Basic**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `connection` | object | Y | 连接管理 | 必填；类型见[Connection](#connection) |
| `retries` | object | Y | 重试设置 | 必填；类型见[Retries](#retries) |
| `buffers` | object | Y | 缓冲设置 | 必填；类型见[Buffers](#buffers) |
| `timeouts` | object | Y | 超时设置 | 必填；类型见[Timeouts](#timeouts) |

**Connection**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `max_idle_conn_per_rs` | int | Y | 连接池：每个BFE实例为集群中每个RS维持的空闲长连接数。一般情况下无需特别维持，设置为0；设置为非0时可以提升转发性能 | 取值≥0 |
| `cancel_on_client_close` | bool | Y | 连接是否级联关闭：设置为true时，当客户端关闭连接后，BFE同时关闭对应RS的连接；设置为false时，BFE按默认策略关闭对应RS的连接 | 必填 |

**Retries**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `max_retry_in_subcluster` | int | Y | 同一个子集群内重试次数 | 取值≥0 |
| `max_retry_cross_subcluster` | int | Y | 跨子集群重试次数 | 取值≥0 |

**Buffers**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `req_write_buffer_size` | int | Y | 接受请求的缓冲字节数 | 取值≥0 |

**Timeouts**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `timeout_conn_serv` | int | Y | 连接后端超时(ms) | 取值>0 |
| `timeout_response_header` | int | Y | 读后端响应头部超时(ms) | 取值>0 |
| `timeout_readbody_client` | int | Y | 读请求body超时(ms) | 取值>0 |
| `timeout_read_client_again` | int | Y | 与用户的长连接超时(ms) | 取值>0 |
| `timeout_write_client` | int | Y | 写响应超时(ms) | 取值>0 |

**StickySessions**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `session_sticky_type` | string | Y | 会话保持的粒度 | `INSTANCE`（实例级会话保持）/`SUB_CLUSTER`（子集群级别会话保持） |
| `hash_strategy` | string | Y | 会话保持策略 | `CLIENT_IP_ONLY`（根据client ip做会话保持）/`CLIENT_ID_ONLY`（根据请求中header做会话保持，默认值）/`CLIENT_ID_PREFERED`（优先基于特定header，如果请求中没有对应header，则使用client ip） |
| `hash_header` | string | N | 指定CLIENT_ID使用的header | 当`hash_strategy`非`CLIENT_IP_ONLY`时必填；非空时长度 2-255 字符；当使用cookie作为会话保持的哈希key时，数据格式为`Cookie:${key}` |

**PassiveHealthCheck**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `schema` | string | N | 健康检查请求的协议 | - |
| `interval` | int | Y | 连续健康检查的时间间隔 | 取值≥1；单位ms |
| `failnum` | int | Y | 进入健康检查的失败次数阈值：连续转发失败多次后，BFE进入健康检查状态，对下游RS发起探活 | 取值≥1 |
| `host` | string | Y | 健康检查请求的域名 | 必填；合法域名或IP地址；长度 1-255 字符 |
| `uri` | string | Y | 健康检查请求的URI | 必填；长度 1-255 字符；必须以`/`开头 |
| `statuscode` | int | Y | 期望的健康检查返回码 | 取值≥0；如果需要忽略返回码，此处可以填0 |

**约束**

- `name`必须全局唯一，创建后不可修改。
- 挂载的子集群必须满足：未被其他集群挂载（未挂载时子集群的`product_name`字段为空产品线场景下对应cluster_name为空串）；子集群必须已经就绪（ready=true）。
- 转发规则中使用到的集群，必须是已经就绪的状态，否则API服务器拒绝提交。

## 2. 接口清单

### 2.1 创建集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建产品的集群 | - |
| 端点 | /products/{product_name}/clusters | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**输入参数（Body）**

同数据模型字段说明。

**HTTP BODY参数示例**

```json
{
    "name": "news_static",
    "description": "新闻静态页面集群",
    "basic": {
        "connection": {
            "max_idle_conn_per_rs": 0,
            "cancel_on_client_close": false
        },
        "retries": {
            "max_retry_in_subcluster": 2,
            "max_retry_cross_subcluster": 0
        },
        "buffers": {
            "req_write_buffer_size": 512
        },
        "timeouts": {
            "timeout_conn_serv": 50000,
            "timeout_response_header": 50000,
            "timeout_readbody_client": 30000,
            "timeout_read_client_again": 30000,
            "timeout_write_client": 60000
        }
    },
    "sticky_sessions": {
        "session_sticky_type": "INSTANCE",
        "hash_strategy": "CLIENT_ID_ONLY",
        "hash_header": "Cookie:USERID"
    },
    "sub_clusters": [
        "sub_cluster_1",
        "sub_cluster_2"
    ],
    "scheduler": {
        "bfe-cluster1.sk": {
            "sub_cluster_1": 100,
            "sub_cluster_2": 0
        }
    },
    "passive_health_check": {
        "interval": 1000,
        "failnum": 10,
        "host": "news.bfe-networks.com",
        "uri": "/index.html",
        "statuscode": 200
    }
}
```

**执行逻辑**

1. 校验参数合法性（挂载的子集群必须就绪且未被其他集群挂载）。
2. 创建集群记录。
3. 返回集群信息。

**返回数据（Data内容）**

同数据模型。

### 2.2 集群列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 产品线的所有集群列表 | - |
| 端点 | /products/{product_name}/clusters | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 查询产品线下的全部集群。
2. 返回集群列表。

**返回数据（Data内容）**

数组，元素字段同数据模型。

### 2.3 集群详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 产品线的单个集群详情 | - |
| 端点 | /products/{product_name}/clusters/{cluster_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 返回集群信息。

**返回数据（Data内容）**

同数据模型。

### 2.4 更新集群基本配置

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 更新集群基本信息 | 可编辑描述信息、Basic配置段、sticky_sessions配置段、passive_health_check配置段 |
| 端点 | /products/{product_name}/clusters/{cluster_name} | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**输入参数（Body）**

可修改字段含义同创建接口（`description`、`basic`、`sticky_sessions`、`passive_health_check`）。

**约束**

- 不支持通过本接口修改`sub_clusters`，挂载子集群请调用2.5更新集群的子集群接口。
- 不支持通过本接口修改`scheduler`，流量调度请调用[内网调度](traffic.md)接口。

**HTTP BODY参数示例**

```json
{
    "description": "新闻静态页面集群",
    "basic": {
        "connection": {
            "max_idle_conn_per_rs": 0,
            "cancel_on_client_close": false
        },
        "retries": {
            "max_retry_in_subcluster": 2,
            "max_retry_cross_subcluster": 0
        },
        "buffers": {
            "req_write_buffer_size": 512
        },
        "timeouts": {
            "timeout_conn_serv": 50000,
            "timeout_response_header": 50000,
            "timeout_readbody_client": 30000,
            "timeout_read_client_again": 30000,
            "timeout_write_client": 60000
        }
    },
    "sticky_sessions": {
        "session_sticky_type": "INSTANCE",
        "hash_strategy": "CLIENT_ID_ONLY",
        "hash_header": "Cookie:USERID"
    },
    "passive_health_check": {
        "interval": 1000,
        "failnum": 10,
        "host": "news.bfe-networks.com",
        "uri": "/index.html",
        "statuscode": 200
    }
}
```

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 更新集群基本配置。
3. 返回更新后的集群信息。

**返回数据（Data内容）**

同数据模型。

### 2.5 更新集群的子集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 在集群上，更新挂载的子集群列表 | - |
| 端点 | /products/{product_name}/clusters/{cluster_name}/sub-clusters | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| sub_clusters | []string | 子集群名字列表 | Y | - | 必填；至少1个元素；元素类型为 [SubClusterName](../README.md#8-子集群名称subclustername)；子集群必须已就绪（ready=true）且未被其他集群挂载 |

**HTTP BODY参数示例**

```json
{
    "sub_clusters": [
        "sub_cluster_1",
        "sub_cluster_2"
    ]
}
```

**约束**

- 新增子集群时，集群的流量调度默认将子集群的流量分流比例设置为0。
- 摘除一个子集群时，必须先调用流量调度接口，将子集群上的流量切走（分流比例置为0）。
- 挂载的子集群必须满足：子集群必须没有被其他集群挂载；子集群必须已经就绪（ready=true）。

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 全量重挂载子集群列表。
3. 返回更新后的集群信息。

**返回数据（Data内容）**

同数据模型。

### 2.6 删除集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除产品线的集群 | - |
| 端点 | /products/{product_name}/clusters/{cluster_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 删除集群记录。
3. 返回被删除的集群信息。

**返回数据（Data内容）**

同数据模型。

### 2.7 集群就绪状态获取

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取集群是否就绪的状态（可以承接线上流量） | 当前，集群默认是就绪的 |
| 端点 | /products/{product_name}/clusters/{cluster_name}/ready | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 返回集群就绪状态。

**返回数据（Data内容）**

| 参数名 | 类型 | 说明 |
| - | - | - |
| name | string | 集群名 |
| ready | bool | 集群是否就绪（可以承接线上流量） |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "news_static",
        "ready": false
    }
}
```

---
