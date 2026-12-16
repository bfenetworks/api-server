# 认证/授权

本文档描述认证和授权的相关接口。

认证包括两大类：
- 普通用户，使用用户名和密码登录
- Token

**认证方式**

API请求时需将凭证放入Header的`Authorization`头中，当前有如下形式：
- Session Key：`Authorization: Session {session_key}`，比如：`Authorization: Session sxddxefda8`
- Token：`Authorization: Token {token}`，比如：`Authorization: Token daalkfjdkx`

**Scope划分**

当前，所有的资源被划分为如下三个scope：

| Scope | 说明 |
| - | - |
| `Product` | 产品线资源，比如产品线的转发规则 |
| `Support` | 导出类资源，用于BFE数据面模块从API-Server导出所需要的配置 |
| `System` | 全部的权限，包括全局配置（比如BFECluster）、产品线资源和导出类资源 |

**约束**

- 对于普通用户和token都会设定可访问资源的scope，只能访问scope内资源。
- 如果设定的scope为Product，还需要进一步校验是否具有某个产品线的权限。

## 1. 数据模型

**用户（User）**

```json
{
    "user_name": "user_demo",
    "is_admin": true
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 |
| - | - | - | - |
| `user_name` | string | 用户名 | 全局唯一 |
| `is_admin` | bool | 是否是系统管理员 | 为`true`时具有System（所有）的权限，否则为Product的权限 |

**Token**

```json
{
    "name": "token_demo",
    "product_name": "product_demo",
    "token": "Xim4h3tR_Gp7o4h",
    "scope": "Product"
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 |
| - | - | - | - |
| `name` | string | token名字 | 必须全局唯一 |
| `product_name` | string | 绑定的产品线名 | scope为Product时绑定一个产品线 |
| `token` | string | token的值 | 用于请求头鉴权 |
| `scope` | string | scope | `System`/`Product`/`Support` |

**会话密钥（SessionKey）**

```json
{
    "user_name": "user_demo",
    "session_key": "iMQW0z5ZwK_6FnPPT7Xj",
    "is_admin": false
}
```

**字段说明**

| 字段 | 类型 | 说明 | 可能取值 |
| - | - | - | - |
| `user_name` | string | 用户名 | - |
| `session_key` | string | 会话密钥 | 在后续请求中需要在Header中带上该值，格式为`Authorization: Session {session_key}` |
| `is_admin` | bool | 是否是系统管理员 | 为`true`时具有System（所有）的权限 |

## 2. 用户接口

### 2.1 创建用户

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建用户 | - |
| 端点 | /auth/users | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；创建时不能为保留名（admin/root/system） |
| password | string | 用户密码 | Y | 当type为normal时必填 | type为normal时必填；类型为 [Password](../README.md#2-用户密码password) |
| is_admin | bool | 是否是系统管理员 | Y | 如果是，就是有System的权限，不然就是Product的权限 | - |
| type | string | 用户类型 | N | 默认normal | 取值`jwt`/`normal`；默认`normal`；为`jwt`时密码非必填 |

**HTTP BODY参数示例**

```json
{
    "user_name": "user_demo",
    "password": "password@baidu.com",
    "is_admin": true,
    "type": "normal"
}
```

**执行逻辑**

1. 校验参数合法性。
2. 按`is_admin`写入对应scope（`true`→System；`false`→Product）。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.2 删除用户

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除用户 | - |
| 端点 | /auth/users/{user_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 待删除的用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在 |

**执行逻辑**

1. 根据`user_name`查找用户。
2. 删除用户记录。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.3 重置用户密码

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 重置用户密码 | - |
| 端点 | /auth/users/{user_name}/passwd | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 待修改密码的用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| old_password | string | 旧的用户密码 | N | 当被修改的用户为当前登录用户时必填 | 可选；与被修改用户当前密码一致 |
| password | string | 用户新密码 | Y | - | 必填；类型为 [Password](../README.md#2-用户密码password) |

**HTTP BODY参数示例**

```json
{
    "old_password": "manager2123@$",
    "password": "manager2123@$"
}
```

**约束**

- 当被修改的用户为当前登录用户时，必须填入旧密码。

**执行逻辑**

1. 校验参数合法性（本人修改时校验旧密码）。
2. 更新用户密码。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.4 获取用户列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 查看用户列表 | - |
| 端点 | /auth/users | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（Query）**

无。

**执行逻辑**

1. 查询所有用户。
2. 返回用户列表。

**返回数据（Data内容）**

数组，每个元素为一个用户。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "user_name": "user_demo1",
            "is_admin": true
        },
        {
            "user_name": "user_demo",
            "is_admin": false
        }
    ]
}
```

### 2.5 获取用户详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取单个用户信息 | - |
| 端点 | /auth/users/{user_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在；仅支持normal类型用户 |

**执行逻辑**

1. 根据`user_name`查找用户。
2. 查询该用户有权限的产品线列表。
3. 返回用户详情。

**返回数据（Data内容）**

| 参数名 | 类型 | 说明 |
| - | - | - |
| user_name | string | 用户名 |
| is_admin | bool | 是否为系统管理员 |
| products | []string | 有权限的产品线列表 |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "user_name": "user_demo",
        "is_admin": false,
        "products": ["product_demo"]
    }
}
```

### 2.6 设置用户是否具有管理员权限

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 设置用户是否有管理员权限 | - |
| 端点 | /auth/users/{user_name}/is_admin | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 待修改权限的用户的用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| is_admin | bool | 是否为系统管理员 | Y | 系统管理员有System（所有）的权限 | - |

**HTTP BODY参数示例**

```json
{
    "is_admin": true
}
```

**执行逻辑**

1. 根据`user_name`查找用户。
2. 更新用户的管理员权限（scope）。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.7 为用户增加某个产品线的授权

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 为用户增加某个产品线的授权 | - |
| 端点 | /auth/users/{user_name}/products/{product_name} | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在；仅支持normal类型用户 |
| product_name | string | 产品线名 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 根据`user_name`查找用户。
2. 建立用户与产品线的授权关系。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.8 对用户取消某个产品线的授权

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 对用户取消某个产品线的授权 | - |
| 端点 | /auth/users/{user_name}/products/{product_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在；仅支持normal类型用户 |
| product_name | string | 产品线名 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 根据`user_name`查找用户。
2. 解除用户与产品线的授权关系。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 2.9 获取对指定产品线有权限的用户列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取对指定产品线有权限的用户列表 | - |
| 端点 | /auth/users/actions/search-by-product/{product_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**输入参数（Query）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| type | string | 用户类型 | N | - | 取值`jwt`/`normal`（仅统计该类型用户） |

**执行逻辑**

1. 根据`product_name`查找产品线。
2. 查询对该产品线有权限的用户。
3. 返回用户列表。

**返回数据（Data内容）**

数组，每个元素为一个用户。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "user_name": "user_demo",
            "is_admin": false
        }
    ]
}
```

## 3. Session Key接口

### 3.1 使用账号名密码创建session key

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 使用账号密码得到session key（可用来登录） | - |
| 端点 | /auth/session-keys | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| user_name | string | 用户名 | Y | - | 必填；类型为 [UserName](../README.md#1-用户名username)；对应用户必须存在，密码必须正确 |
| password | string | 用户密码 | Y | - | 必填；与当前密码一致 |

**HTTP BODY参数示例**

```json
{
    "user_name": "manager2",
    "password": "manager2123@$"
}
```

**执行逻辑**

1. 使用用户名密码完成认证。
2. 生成session key。
3. 返回用户信息及session key。

**返回数据（Data内容）**

| 参数名 | 类型 | 说明 |
| - | - | - |
| user_name | string | 用户名 |
| session_key | string | 会话密钥 |
| is_admin | bool | 是否是系统管理员 |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "user_name": "user_demo",
        "session_key": "iMQW0z5ZwK_6FnPPT7Xj",
        "is_admin": false
    }
}
```

### 3.2 删除session key

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除session key | - |
| 端点 | /auth/session-keys/{session_key} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| session_key | string | 待删除的session key | Y | - | 必填；必须引用未过期的Session Key |

**执行逻辑**

1. 销毁指定的session key。
2. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

## 4. Token接口

### 4.1 创建Token

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 创建Token（同时完成产品线绑定） | - |
| 端点 | /auth/tokens | - |
| 版本 | v1 | - |
| method | POST | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| name | string | token名字 | Y | 必须全局唯一 | 必填；类型为 [TokenName](../README.md#3-token-名称tokenname) |
| scope | string | scope | Y | 只能指定一个scope | 取值`System`/`Product`/`Support` |
| product_name | string | 产品线名 | N | 如果scope为Product，必须且只能绑定一个产品线 | scope为Product时必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**HTTP BODY参数示例**

```json
{
    "name": "token_demo",
    "scope": "Product",
    "product_name": "product_demo"
}
```

**执行逻辑**

1. 校验参数合法性（scope为Product时校验产品线）。
2. 创建Token并完成绑定。
3. 返回Token值。

**返回数据（Data内容）**

| 参数名 | 类型 | 说明 |
| - | - | - |
| token | string | token的值；在后续请求中需要在Header中带上该值，格式为`Authorization: Token {token}` |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "token": "Px2szn6R1HQo-WRSIJyt"
    }
}
```

### 4.2 删除Token

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 删除token | - |
| 端点 | /auth/tokens/{token_name} | - |
| 版本 | v1 | - |
| method | DELETE | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| token_name | string | 待删除的token name | Y | - | 必填；类型为 [TokenName](../README.md#3-token-名称tokenname)；对应token必须存在 |

**执行逻辑**

1. 根据`token_name`查找token。
2. 删除token记录。
3. 返回成功状态（Data为null）。

**返回数据（Data内容）**

无

### 4.3 查看Token详情

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 查看Token详情 | - |
| 端点 | /auth/tokens/{token_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| token_name | string | token name | Y | - | 必填；类型为 [TokenName](../README.md#3-token-名称tokenname)；对应token必须存在 |

**执行逻辑**

1. 根据`token_name`查找token。
2. 返回token详情。

**返回数据（Data内容）**

| 参数名 | 类型 | 说明 |
| - | - | - |
| name | string | token名字 |
| product_name | string | 产品线名 |
| token | string | token的值 |
| scope | string | scope |

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "token_demo",
        "product_name": "product_demo",
        "token": "Xim4h3tR_Gp7o4h",
        "scope": "Product"
    }
}
```

### 4.4 查看Token列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 查看Token列表 | - |
| 端点 | /auth/tokens | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（Query）**

无。

**执行逻辑**

1. 查询所有token。
2. 返回token列表。

**返回数据（Data内容）**

数组，每个元素为token对象（详见4.3查看Token详情）。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "name": "token_demo",
            "product_name": "product_demo",
            "token": "Xim4h3tR_Gp7o4h",
            "scope": "Product"
        }
    ]
}
```

### 4.5 获取对指定产品线有权限的Token列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取对指定产品线有权限的Token列表 | - |
| 端点 | /auth/tokens/actions/search-by-product/{product_name} | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 根据`product_name`查找产品线。
2. 查询绑定该产品线的token。
3. 返回token列表。

**返回数据（Data内容）**

数组，每个元素为一个token对象（详见4.3查看Token详情）。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": [
        {
            "name": "token_demo",
            "product_name": "product_demo",
            "token": "Xim4h3tR_Gp7o4h",
            "scope": "Product"
        }
    ]
}
```

---
