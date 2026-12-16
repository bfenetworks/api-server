# 子集群

## 1. 数据模型

```json
{
    "name": "subcluster_demo",
    "instance_pool": "pool_demo",
    "ready": true,
    "description": "description message",
    "product_name": "product_demo"
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
| - | - | - | - | - |
| `name` | string | 子集群名字 | 一个产品线内子集群名字唯一 | 必填；类型为 [SubClusterName](../README.md#8-子集群名称subclustername) |
| `instance_pool` | string | 子集群关联的实例池 | - | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的实例池 |
| `description` | string | 子集群描述信息 | - | 可选；类型为 [Description](../README.md#12-描述description) |
| `ready` | bool | 子集群是否就绪 | - | 只读；只有已就绪的子集群可以被挂载到集群，准备接入流量 |
| `product_name` | string | 子集群所属的产品线名字 | - | 只读 |

## 2. 接口清单

### 2.1 创建子集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建子集群 | - |
| 端点 | /products/{product_name}/sub-clusters | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | 子集群名字 | Y | 一个产品线内子集群名字唯一 | 必填；类型为 [SubClusterName](../README.md#8-子集群名称subclustername) |
| instance_pool | string | 子集群关联的实例池 | Y | 必须是实例池的完整名字：`{product_name}.{instance_pool_name}` | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的实例池 |
| description | string | 子集群描述信息 | N | - | 可选；类型为 [Description](../README.md#12-描述description) |

**HTTP BODY参数示例**

```json
{
    "name": "subcluster_demo",
    "instance_pool": "pool_demo",
    "description": "description message"
}
```

**执行逻辑**

1. 校验参数合法性。
2. 创建子集群记录。
3. 返回子集群信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "subcluster_demo",
        "instance_pool": "pool_demo",
        "ready": true,
        "description": "description message",
        "product_name": "product_demo"
    }
}
```

### 2.2 子集群详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取子集群详情 | - |
| 端点 | /products/{product_name}/sub-clusters/{sub_cluster_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| sub_cluster_name | string | 子集群名字 | Y | - | 必填；类型为 [SubClusterName](../README.md#8-子集群名称subclustername)；必须引用已存在的子集群 |

**执行逻辑**

1. 根据`sub_cluster_name`查找子集群。
2. 返回子集群信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建子集群成功返回示例。

### 2.3 子集群列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取产品线的子集群列表 | - |
| 端点 | /products/{product_name}/sub-clusters | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 查询产品线下的全部子集群。
2. 返回子集群列表。

**返回数据（Data内容）**

Data为数组，元素字段同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "name": "subcluster_demo",
            "instance_pool": "pool_demo",
            "ready": true,
            "description": "description message",
            "product_name": "product_demo"
        }
    ]
}
```

### 2.4 更新子集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 更新子集群配置 | - |
| 端点 | /products/{product_name}/sub-clusters/{sub_cluster_name} | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| sub_cluster_name | string | 子集群名字 | Y | - | 必填；类型为 [SubClusterName](../README.md#8-子集群名称subclustername)；必须引用已存在的子集群 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| description | string | 子集群描述信息 | N | - | 可选；类型为 [Description](../README.md#12-描述description) |

**HTTP BODY参数示例**

```json
{
    "description": "description message"
}
```

**执行逻辑**

1. 根据`sub_cluster_name`查找子集群。
2. 更新子集群描述信息。
3. 返回更新后的子集群信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建子集群成功返回示例。

### 2.5 删除子集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除子集群 | - |
| 端点 | /products/{product_name}/sub-clusters/{sub_cluster_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| sub_cluster_name | string | 子集群名字 | Y | - | 必填；类型为 [SubClusterName](../README.md#8-子集群名称subclustername)；必须引用已存在的子集群 |

**执行逻辑**

1. 根据`sub_cluster_name`查找子集群。
2. 删除子集群记录。
3. 返回被删除的子集群信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建子集群成功返回示例。

---
