# 证书

## 1. 数据模型

```json
{
    "cert_name": "cert_demo",
    "description": "abc",
    "is_default": true,
    "cert_file_name": "demo_cert_file_name",
    "cert_file_content": "-----BEGIN ...-----END CERTIFICATE-----",
    "key_file_name": "demo_key_file_name",
    "key_file_content": "-----BEGIN RSA PRIVATE KEY-----...-----END RSA PRIVATE KEY-----",
    "expired_date": "2021-08-23 16:02:31"
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 | 合法性条件 |
|------|------|------|----------|------------|
| `cert_name` | string | 证书名 | 必须全局唯一 | 必填；类型为 [CertName](../README.md#4-证书名称certname)；创建后不可修改 |
| `description` | string | 证书描述 | - | 必填；类型为 [Description](../README.md#12-描述description) |
| `is_default` | bool | 是否是默认证书 | 全局必须有且只有一个默认证书 | 必填；全局必须有且只有一个默认证书 |
| `cert_file_name` | string | 主证书文件名 | - | 必填；长度 2-255 字符；不能与已有证书/密钥文件名重复 |
| `cert_file_content` | string | 主证书文件内容 | - | 必填；须为合法 PEM 格式 X.509 证书；须与 `key_file_content` 匹配；返回时不包含 |
| `key_file_name` | string | 主证书Key名 | - | 必填；长度 2-255 字符；不能与已有证书/密钥文件名重复 |
| `key_file_content` | string | 主证书Key文件内容 | - | 必填；须为合法 PEM 格式私钥；须与 `cert_file_content` 匹配；返回时不包含 |
| `expired_date` | string | 主证书过期时间 | 如`2021-08-23 16:02:31` | 必填；格式 `YYYY-MM-DD HH:MM:SS` |

**约束**

- 全局必须有且只有一个默认证书。
- 默认证书不能被删除。
- `cert_file_content`、`key_file_content`不返回。

## 2. 接口清单

### 2.1 创建证书

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建证书 | - |
| 端点 | /certificates | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

同数据模型字段说明（`expired_date`亦需在创建时传入）。

**HTTP BODY参数示例**

```json
{
    "cert_name": "cert_demo",
    "description": "abc",
    "is_default": true,
    "cert_file_name": "demo_cert_file_name",
    "cert_file_content": "-----BEGIN ...-----END CERTIFICATE-----",
    "key_file_name": "demo_key_file_name",
    "key_file_content": "-----BEGIN RSA PRIVATE KEY-----...-----END RSA PRIVATE KEY-----",
    "expired_date": "2021-08-23 16:02:31"
}
```

**执行逻辑**

1. 校验参数合法性。
2. 创建证书记录。
3. 返回证书元数据（不包含`cert_file_content`和`key_file_content`）。

**返回数据（Data内容）**

`cert_file_content`、`key_file_content`不返回，其他字段含义同数据模型。

| 参数名 | 类型 | 说明 |
| - | - | - |
| cert_name | string | 证书名 |
| description | string | 证书描述 |
| is_default | bool | 是否是默认证书 |
| cert_file_name | string | 主证书文件名 |
| key_file_name | string | 主证书Key名 |
| expired_date | string | 主证书过期时间 |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "cert_name": "cert_demo",
        "description": "abc",
        "is_default": true,
        "cert_file_name": "demo_cert_file_name",
        "key_file_name": "demo_key_file_name",
        "expired_date": "2021-08-23 16:02:31"
    }
}
```

### 2.2 证书列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取全体证书信息列表 | - |
| 端点 | /certificates | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（Query）**

无。

**执行逻辑**

1. 查询所有证书。
2. 返回证书列表（不包含`cert_file_content`和`key_file_content`）。

**返回数据（Data内容）**

Data为数组，元素字段同2.1创建证书返回数据。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "cert_name": "cert_demo",
            "description": "abc",
            "is_default": true,
            "cert_file_name": "demo_cert_file_name",
            "key_file_name": "demo_key_file_name",
            "expired_date": "2021-08-23 16:02:31"
        }
    ]
}
```

### 2.3 更新证书为默认证书

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 更新证书为默认证书 | - |
| 端点 | /certificates/{cert_name}/default | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| cert_name | string | 证书名称 | Y | - | 必填；类型为 [CertName](../README.md#4-证书名称certname)；必须引用已存在的证书 |

**约束**

- 更新为默认证书时，旧的默认证书自动变为非默认证书。

**执行逻辑**

1. 根据`cert_name`查找证书。
2. 将旧的默认证书更新为非默认。
3. 将目标证书更新为默认证书。
4. 返回目标证书元数据。

**返回数据（Data内容）**

同2.1创建证书返回数据。

**成功返回示例**

同2.1创建证书成功返回示例。

### 2.4 删除证书

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除证书 | - |
| 端点 | /certificates/{cert_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| cert_name | string | 证书名称 | Y | - | 必填；类型为 [CertName](../README.md#4-证书名称certname)；必须引用已存在的证书 |

**约束**

- 默认证书不能被删除，全局必须有一个默认证书。

**执行逻辑**

1. 根据`cert_name`查找证书。
2. 删除证书记录。
3. 返回被删除的证书元数据。

**返回数据（Data内容）**

同2.1创建证书返回数据。

**成功返回示例**

同2.1创建证书成功返回示例。

---
