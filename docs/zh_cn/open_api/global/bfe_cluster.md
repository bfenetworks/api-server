# BFE集群

## 1. 数据模型

```json
{
    "name": "bfe-cluster1.sk",
    "pool": "bfe-cluster1.pool1"
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
|------|------|------|----------|------------|
| `name` | string | BFE集群的名字 | 必须全局唯一 | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername) |
| `pool` | string | BFE集群关联的实例池的名字 | - | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的BFE实例池 |

## 2. 接口清单

### 2.1 创建BFE集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建BFE集群 | - |
| 端点 | /bfe-clusters | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | BFE集群的名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername) |
| pool | string | BFE集群关联的实例池的名字 | Y | - | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的BFE实例池 |

**HTTP BODY参数示例**

```json
{
    "name": "bfe-cluster1.sk",
    "pool": "bfe-cluster1.pool1"
}
```

**执行逻辑**

1. 校验参数合法性。
2. 创建BFE集群记录。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.2 BFE集群列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取BFE集群列表 | - |
| 端点 | /bfe-clusters | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（Query）**

无。

**执行逻辑**

1. 查询所有BFE集群。
2. 返回BFE集群列表。

**返回数据（Data内容）**

Data为数组，元素字段同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "name": "bfe-cluster1.sk",
            "pool": "bfe-cluster1.pool1"
        },
        {
            "name": "bfe-cluster2.bj",
            "pool": "bfe-cluster2.pool1"
        }
    ]
}
```

### 2.3 删除BFE集群

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除BFE集群 | - |
| 端点 | /bfe-clusters/{name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | BFE集群的名字 | Y | - | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已存在的BFE集群 |

**执行逻辑**

1. 根据`name`查找BFE集群。
2. 删除BFE集群记录。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

---
