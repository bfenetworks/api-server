# 内网调度

## 1. 数据模型

```json
{
    "cluster": "cluster-demo",
    "scheduler": {
        "bfe-cluster1.sk": {
            "sub_cluster_1": 100,
            "sub_cluster_2": 0,
            "GSLB_BLACKHOLE": 0
        },
        "bfe-cluster2.xl": {
            "sub_cluster_1": 40,
            "sub_cluster_2": 60,
            "GSLB_BLACKHOLE": 0
        }
    }
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 |
| - | - | - | - |
| `cluster` | string | 集群名 | - |
| `scheduler` | object | 流量调度配置矩阵 | 详细说明见[调度配置说明](#调度配置说明) |

## 调度配置说明

`scheduler`为流量调度的配置矩阵：
- 每个BFE集群是一个配置项，例如：`bfe-cluster1.sk`
- 每个BFE集群分流到每个子集群的流量，通过0-100之间的数字指定
    - 例如：`"sub_cluster_1": 100` 即100%分流到sub_cluster_1
    - 例如：`"sub_cluster_1": 40`和`"sub_cluster_2": 60`，表示分别分流40%和60%到sub_cluster_1和sub_cluster_2
- 每个BFE集群都可以强制分流到黑洞，即`GSLB_BLACKHOLE`分流项
- 每个BFE集群，分流目标的总比例之和必须是100

## 2. 接口清单

### 2.1 调度配置获取

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取某集群的调度配置 | - |
| 端点 | /products/{product_name}/clusters/{cluster_name}/scheduler | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 返回集群的调度配置。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "cluster": "cluster-demo",
        "scheduler": {
            "bfe-cluster1.sk": {
                "sub_cluster_1": 100,
                "sub_cluster_2": 0,
                "GSLB_BLACKHOLE": 0
            },
            "bfe-cluster2.xl": {
                "sub_cluster_1": 40,
                "sub_cluster_2": 60,
                "GSLB_BLACKHOLE": 0
            }
        }
    }
}
```

### 2.2 设置调度参数

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 设置产品线的调度参数 | - |
| 端点 | /products/{product_name}/clusters/{cluster_name}/scheduler | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| cluster_name | string | 集群名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的集群 |

**输入参数（Body）**

调度配置矩阵，含义见[调度配置说明](#调度配置说明)。

**约束**

- 每个BFE集群的分流目标比例之和必须是100。
- 每个分流比例取值范围为0-100。
- 每个BFE集群都可以配置强制分流到黑洞的分流项`GSLB_BLACKHOLE`。

**HTTP BODY参数示例**

```json
{
    "bfe-cluster1.sk": {
        "sub_cluster_1": 100,
        "sub_cluster_2": 0,
        "GSLB_BLACKHOLE": 0
    },
    "bfe-cluster2.xl": {
        "sub_cluster_1": 0,
        "sub_cluster_2": 100,
        "GSLB_BLACKHOLE": 0
    }
}
```

**执行逻辑**

1. 根据`cluster_name`查找集群。
2. 全量更新调度配置。
3. 返回更新后的调度配置。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1调度配置获取成功返回示例。

---
