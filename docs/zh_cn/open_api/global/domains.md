# 域名

## 1. 数据模型

```json
{
    "name": "static.bfe-networks.com"
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
|------|------|------|----------|------------|
| `name` | string | 域名 | 一个产品线内域名唯一 | 必填；类型为 [DomainName](../README.md#9-域名domainname) |

## 2. 接口清单

### 2.1 添加域名

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 为产品线添加域名 | - |
| 端点 | /products/{product_name}/domains | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | 添加的域名 | Y | - | 必填；类型为 [DomainName](../README.md#9-域名domainname) |

**HTTP BODY参数示例**

```json
{
    "name": "static.bfe-networks.com"
}
```

**执行逻辑**

1. 校验参数合法性。
2. 为产品线创建域名记录。
3. 返回域名信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "static.bfe-networks.com"
    }
}
```

### 2.2 域名列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取产品线的域名列表 | - |
| 端点 | /products/{product_name}/domains | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 查询产品线下的全部域名。
2. 返回域名列表。

**返回数据（Data内容）**

为一个字符串数组，每个元素为域名。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        "www.bfe-networks.com",
        "static.bfe-networks.com"
    ]
}
```

### 2.3 删除域名

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除产品线的域名 | - |
| 端点 | /products/{product_name}/domains/{domain_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| domain_name | string | 待删除的域名 | Y | - | 必填；类型为 [DomainName](../README.md#9-域名domainname)；必须引用已存在的域名 |

**执行逻辑**

1. 根据`domain_name`查找域名。
2. 删除域名记录。
3. 返回被删除的域名信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1添加域名成功返回示例。

### 2.4 域名使用情况

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 查看域名是否被使用 | - |
| 端点 | /products/{product_name}/domains/{domain_name}/use-status | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |
| domain_name | string | 待查询的域名 | Y | - | 必填；类型为 [DomainName](../README.md#9-域名domainname)；必须引用已存在的域名 |

**执行逻辑**

1. 根据`domain_name`查找域名。
2. 检查域名是否被条件表达式等对象引用。
3. 返回使用情况。

**返回数据（Data内容）**

| 参数名 | 类型 | 参数含义 | 补充描述 |
| - | - | - | - |
| be_used | bool | 是否被使用 | - |
| dep_type | string | 被依赖对象的类型 | 只有被使用时才返回，当前只有一种类型ConditionExpression，表示域名被某个条件表达式引用 |
| dep_name | string | 被依赖对象的名字 | 使用当前域名的条件表达式名字 |

说明：如果有多个被依赖的对象，只返回第一个。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "be_used": true,
        "dep_type": "ConditionExpression",
        "dep_name": "rule_name_abc"
    }
}
```

---
