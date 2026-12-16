# 产品线实例池

## 1. 数据模型

```json
{
    "name": "product1.instance_pool2",
    "instances": [
        {
            "hostname": "hostname1",
            "ip": "10.70.29.3",
            "weight": 1,
            "ports": {
                "Default": 80
            },
            "tags": {
                "tag1": "val1"
            }
        }
    ]
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
| - | - | - | - | - |
| `name` | string | 实例池的完整名字 | 格式为`{product_name}.{instance_pool_name}` | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；前缀必须与URL中`product_name`一致 |
| `instances` | []object | 实例列表 | - | 必填；至少1个元素；元素类型见下表 |

`instances`元素结构：

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `hostname` | string | Y | 实例所在的主机名；没有主机名时可填写主机的IP地址 | 必填；类型为 [Hostname](../README.md#10-主机名hostname) |
| `ip` | string | Y | 实例的IP地址 | 必填；类型为 [IP Address](../README.md#11-ip-地址ip-address) |
| `weight` | int | Y | 实例的权重 | 必填；取值范围 0-100 的整数 |
| `ports` | map[string]int | Y | 实例上的端口，每个端口有一个名字 | 必填；至少1个端口；每个端口为 1-65535 的整数；端口名仅允许字母、数字、`_`、`-`；每个实例必须有名为`Default`的默认端口 |
| `tags` | map[string]string | Y | 实例上的标签，每个标签是一个key/value对，value必须是字符串 | 必填；至少1个标签；key/value 为可见字符串，不含控制字符 |

**约束**

- `name`格式为`{product_name}.{instance_pool_name}`，产品线名字必须与URL中`product_name`相同。
- 点`.`是一个特殊字符，仅能用于分隔产品线名与实例池名。
- 每个实例的`ports`中必须包含名为`Default`的端口。

## 2. 接口清单

### 2.1 创建实例池

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建产品线的实例池 | - |
| 端点 | /products/{product_name}/instance-pools | - |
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
    "name": "product1.instance_pool2",
    "instances": [
        {
            "hostname": "hostname1",
            "ip": "10.70.29.3",
            "weight": 1,
            "ports": {
                "Default": 80
            },
            "tags": {
                "tag1": "val1"
            }
        }
    ]
}
```

**执行逻辑**

1. 校验参数合法性（`name`须以产品线名为前缀）。
2. 创建实例池记录。
3. 返回实例池信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "product1.instance_pool2",
        "instances": [
            {
                "hostname": "hostname1",
                "ip": "10.70.29.3",
                "weight": 1,
                "ports": {
                    "Default": 80
                },
                "tags": {
                    "tag1": "val1"
                }
            }
        ]
    }
}
```

### 2.2 实例池列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取产品线的实例池列表 | - |
| 端点 | /products/{product_name}/instance-pools | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 查询产品线下的全部实例池。
2. 返回实例池名列表。

**返回数据（Data内容）**

为一个字符串数组，每个元素为实例池名。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        "product1.instance_pool1",
        "product1.instance_pool2"
    ]
}
```

### 2.3 实例池详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取产品线的实例池的详情 | - |
| 端点 | /products/{product_name}/instance-pools/{instance_pool_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| instance_pool_name | string | 实例池名字 | Y | - | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的实例池 |

**执行逻辑**

1. 根据`instance_pool_name`查找实例池。
2. 返回实例池信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建实例池成功返回示例。

### 2.4 更新实例池

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 更新产品线的实例池 | 该更新是全量更新，不支持仅添加部分数据 |
| 端点 | /products/{product_name}/instance-pools/{instance_pool_name} | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| instance_pool_name | string | 实例池名字 | Y | - | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的实例池 |

**输入参数（Body）**

同创建接口。

**约束**

- 该更新是全量更新，不支持仅添加部分数据。
- 实例池名字不可修改。

**HTTP BODY参数示例**

同2.1创建实例池HTTP BODY参数示例。

**执行逻辑**

1. 根据`instance_pool_name`查找实例池。
2. 全量更新实例列表。
3. 返回更新后的实例池信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建实例池成功返回示例。

### 2.5 删除实例池

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除产品线的实例池 | - |
| 端点 | /products/{product_name}/instance-pools/{instance_pool_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| instance_pool_name | string | 实例池名字 | Y | 如果实例池被使用，将删除失败 | 必填；类型为 [PoolName](../README.md#7-实例池名称poolname)；必须引用已存在的实例池 |

**执行逻辑**

1. 根据`instance_pool_name`查找实例池。
2. 删除实例池记录。
3. 返回被删除的实例池信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建实例池成功返回示例。

---
