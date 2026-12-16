# 产品线

## 1. 数据模型

```json
{
    "name": "product-demo",
    "description": "demo product",
    "mail_list": ["op@bfenetwork.com"],
    "phone_list": ["13512341234", "13543214321"],
    "contact_person_list": ["manager@bfenetwork.com"]
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
|------|------|------|----------|------------|
| `name` | string | 产品线名 | 必须全局唯一 | 必填；类型为 [ProductName](../README.md#6-产品线名称productname) |
| `description` | string | 产品线描述 | - | 可选；类型为 [Description](../README.md#12-描述description) |
| `mail_list` | []string | 产品线团队的邮箱的列表 | - | 可选；每个元素须为合法邮箱地址 |
| `phone_list` | []string | 值班电话的列表 | - | 可选；每个元素建议为数字串（如手机号） |
| `contact_person_list` | []string | 接口人邮箱的列表 | - | 可选；每个元素须为合法邮箱地址 |

**约束**

- `name`必须全局唯一，创建后不可更新。

## 2. 接口清单

### 2.1 创建产品线

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建产品线 | - |
| 端点 | /products | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | 产品线名 | Y | 必须全局唯一 | 必填；类型为 [ProductName](../README.md#6-产品线名称productname) |
| description | string | 产品线描述 | N | - | 可选；类型为 Description |
| mail_list | []string | 产品线团队的邮箱的列表 | N | - | 每个元素须为合法邮箱地址 |
| phone_list | []string | 值班电话的列表 | N | - | 每个元素建议为数字串（如手机号） |
| contact_person_list | []string | 接口人邮箱的列表 | N | - | 每个元素须为合法邮箱地址 |

**HTTP BODY参数示例**

```json
{
    "name": "product-demo",
    "description": "demo product",
    "mail_list": ["op@bfenetwork.com"],
    "phone_list": ["13512341234", "13543214321"],
    "contact_person_list": ["manager@bfenetwork.com"]
}
```

**执行逻辑**

1. 校验参数合法性。
2. 创建产品线记录。
3. 返回产品线信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "product-demo",
        "description": "demo product",
        "mail_list": ["op@bfenetwork.com"],
        "phone_list": ["13512341234", "13543214321"],
        "contact_person_list": ["manager@bfenetwork.com"]
    }
}
```

### 2.2 产品线列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取全体产品线信息列表 | - |
| 端点 | /products | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（Query）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| domain | string | 域名 | N | 按产品线下的域名过滤 | 可选；类型为 DomainName |
| cluster | string | 集群名 | N | 按产品线下的集群过滤；当domain查询参数不存在时生效 | 可选；类型为 ClusterName |
| cluster | string | 集群名 | N | 按产品线下的集群过滤；当domain查询参数不存在时生效 | 可选；类型为 [ClusterName](../README.md#5-集群名称clustername) |

**执行逻辑**

1. 根据domain/cluster查询参数（如有）确定目标产品线。
2. 非管理员用户仅返回有权限的产品线。
3. 返回产品线列表。

**返回数据（Data内容）**

Data为数组，元素字段同数据模型。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "name": "product-demo",
            "description": "demo product description",
            "mail_list": ["op@bfenetwork.com"],
            "phone_list": ["13512341234", "13543214321"],
            "contact_person_list": ["manager@bfenetwork.com"]
        },
        {
            "name": "test-product",
            "description": "test product description",
            "mail_list": ["op@bfenetwork.com"],
            "phone_list": ["13512341234"],
            "contact_person_list": ["manager2@bfenetwork.com"]
        }
    ]
}
```

### 2.3 产品线详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取单个产品线信息 | - |
| 端点 | /products/{product_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线；不得为内置产品线（BFE） |

**执行逻辑**

1. 根据`product_name`查找产品线。
2. 返回产品线信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建产品线成功返回示例。

### 2.4 更新产品线

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 更新产品线信息 | - |
| 端点 | /products/{product_name} | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线；不得为内置产品线（BFE） |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| description | string | 产品线描述 | N | - | 可选；类型为 Description |
| mail_list | []string | 产品线团队的邮箱的列表 | N | - | 每个元素须为合法邮箱地址 |
| phone_list | []string | 值班电话的列表 | N | - | 每个元素建议为数字串（如手机号） |
| contact_person_list | []string | 接口人邮箱的列表 | N | - | 每个元素须为合法邮箱地址 |

**约束**

- 部分更新语义：仅更新请求中提交的字段，省略的字段保持原值（建议仍携带完整信息，避免误清空）。
- 产品线名字无法更新。

**HTTP BODY参数示例**

```json
{
    "description": "demo product",
    "mail_list": ["op@bfenetwork.com"],
    "phone_list": ["13512341234"],
    "contact_person_list": ["manager@bfenetwork.com"]
}
```

**执行逻辑**

1. 根据`product_name`查找产品线。
2. 更新产品线信息。
3. 返回更新后的产品线信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建产品线成功返回示例。

### 2.5 删除产品线

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除产品线 | - |
| 端点 | /products/{product_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名称 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线；不得为内置产品线（BFE） |

**执行逻辑**

1. 根据`product_name`查找产品线。
2. 删除产品线记录。
3. 返回被删除的产品线信息。

**返回数据（Data内容）**

同数据模型。

**成功返回示例**

同2.1创建产品线成功返回示例。

---
