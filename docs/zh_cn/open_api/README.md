# 通用说明

# 基本信息

| 项目 | 值 | 说明 |
| - | - | - |
| URL格式 | http://api_server:port/open-api/{ver}/{endpoint}?{arg=value} | 例：http://127.0.0.1:8086/open-api/v1/products |
| 版本 | v1 | - |
| 鉴权方式 | SessionKey / Token | HTTP Authorization Header，详见 [认证/授权](global/auth.md) |

URL各部分说明：

| 部分 | 含义 |
| - | - |
| api_server | 服务器地址，一般是域名或者IP地址 |
| port | API服务的端口号 |
| ver | 当前API的版本 |
| endpoint | REST风格的资源路径 |
| arg | 参数名 |
| value | 参数值 |

若无特殊说明，后续文档的具体API只描述Endpoint。

# 请求参数

请求参数分为：

- URI参数
- Query参数
- Body内容

参数表各列含义：

| 列 | 含义 |
| - | - |
| 参数名 | 参数名，嵌套结构以`.`或`[]`连接 |
| 类型 | 参数的数据类型 |
| 参数含义 | 参数的用途说明 |
| 必填 | Y=必填，N=可选 |
| 补充描述 | 默认值、特殊说明等 |
| 合法性条件 | 参数的合法性约束，违反时返回422 |

请求参数示例：

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| phone_list | []string | 联系人列表 | Y | - | - |
| HealthCheck | object | 健康检查配置 | Y | - | - |
| HealthCheck.Interval | int64 | 健康检查间隔 | Y | 单位ms | 取值>0 |

**HTTP BODY中参数示例**

```json
{
    "name": "bfe",
    "description": "demo product",
    "mail_list": ["op@bfenetwork.com"],
    "phone_list": ["13512341234", "13543214321"],
    "contact_person_list": ["manager@bfenetwork.com"]
}
```

# Method约定

| Method | 含义 |
| - | - |
| GET | 读取 |
| POST | 创建 |
| PATCH | 更新 |
| DELETE | 删除 |

# 返回值格式

所有API的返回值格式：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": json_object
}
```

- **ErrNum**: 返回码
  - 200：调用成功
  - 401：鉴权失败（SessionKey/Token无效或已过期）
  - 402：没有调用权限造成的失败
  - 404：查询/修改/删除不存在的对象时
  - 422：参数不合法造成的失败
  - 500：其他业务逻辑错误，一律返回500
  - 510：集群/分流规则创建时实例池未ready
  - 555：创建重复对象时
- **Data**: 返回的数据结构，调用成功时返回json格式数据，失败时返回null
- **ErrMsg**: 文本消息，成功时为"success"或空串，失败时为相关的错误信息

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "name": "bfe",
        "description": "demo product",
        "mail_list": ["op@bfenetwork.com"],
        "phone_list": ["13512341234", "13543214321"],
        "contact_person_list": ["manager@bfenetwork.com"]
    }
}
```

说明：API文档中各API的返回结果，仅给出Data部分（成功返回示例除外）。

# 鉴权机制

- API使用Token机制鉴权
- 访问时在HTTP Authorization HEADER中加入SessionKey/Token
- 鉴权详细机制见 [认证/授权](global/auth.md)

**认证方式**

API请求时需在Header的`Authorization`中携带凭证：
- Session Key：`Authorization: Session {session_key}`，比如：`Authorization: Session sxddxefda8`
- Token：`Authorization: Token {token}`，比如：`Authorization: Token daalkfjdkx`

**Session Key的使用示例**

```bash
curl http://127.0.0.1:8086/open-api/v1/products/demo/clusters -H "Authorization: Session gc0JnZJpkMBmqJf1dbcV"
```

# 公共参数类型

以下公共类型在多个接口中复用，具体参数合法性条件中通过「类型名」引用。

## 1. 用户名（UserName）

- 长度 1-64 字符。
- 仅允许字母、数字、`_`、`-`、`.`。
- 不能以 `.`、`-`、`_` 开头或结尾。
- 不能包含空白字符。
- 用户与Token分别独立唯一（按 `name + type` 判重，大小写敏感）。
- **创建用户**时不能为保留名：`admin`、`root`、`system`（防止冒用系统内置身份）；按名引用已有用户的端点不受保留名限制。

## 2. 用户密码（Password）

- 长度 8-72 字节（按 UTF-8 字节计）。
- 不能包含空白字符。
- 不能等于对应 `user_name` 或其逆序。
- 库内以不可逆方式存储，不明文落库；重置密码后原 Session Key 同时失效。

## 3. Token 名称（TokenName）

- 长度 1-64 字符；字符集、首尾限制同 [UserName](#1-用户名username)。
- 全局唯一；不能为保留名：`admin`、`system`、`default`。

## 4. 证书名称（CertName）

- 长度 2-64 字符；字符集、首尾限制同 [UserName](#1-用户名username)。
- 全局唯一。

## 5. 集群名称（ClusterName）

- 长度 1-64 字符。
- 仅允许字母、数字、`_`、`-`、`.`。
- 不能以 `.`、`-`、`_` 开头或结尾。
- 全局唯一。

## 6. 产品线名称（ProductName）

- 长度 2-64 字符。
- 仅允许小写字母、数字、`-`、`_`。
- 不能以 `-`、`_` 开头或结尾。
- 全局唯一；创建后不可修改。
- 不能包含 `.`：`.` 是保留分隔符，用于产品线名与实例池名的拼接（如 `{product_name}.{instance_pool_name}`）。

## 7. 实例池名称（PoolName）

- 完整名格式为 `{前缀}.{名称片段}`：BFE实例池前缀固定为 `BFE.`；产品线实例池前缀固定为 `{product_name}.`。
- 名称片段长度 2-64 字符；仅允许小写字母、数字、`-`、`_`；不能以 `-`、`_` 开头或结尾。
- 完整名全局唯一（前缀与URL中的产品线名必须一致）。

## 8. 子集群名称（SubClusterName）

- 长度 2-64 字符。
- 仅允许小写字母、数字、`-`、`_`。
- 不能以 `-`、`_` 开头或结尾。
- 一个产品线内唯一。

## 9. 域名（DomainName）

- 须为合法域名，或合法泛域名（单级通配，如 `*.abc.com`，不匹配 `a.b.abc.com`）。
- 总长度不超过 255 字符；每个标签（`.`分隔）1-63 字符，仅允许字母、数字、连字符，连字符不在标签首尾。
- 全局唯一。
- 新增域名不得与已有泛域名覆盖关系冲突：若已有 `*.abc.com`，则不允许再创建 `x.abc.com`；反之创建 `*.abc.com` 时不得覆盖已有域名。

## 10. 主机名（Hostname）

- 须为符合 RFC 1123 的主机名，或合法的 IPv4/IPv6 地址（无 DNS 时可填 IP）。
- 总长度不超过 255 字符；每个标签长度 2-63 字符（长度≥2为本系统特殊要求）。
- 标签仅允许大小写字母、数字、连字符（`-`），连字符不在标签首尾。

## 11. IP 地址（IP Address）

- 须为合法的 IPv4 地址（点分十进制，4段，每段 0-255）或 IPv6 地址。

## 12. 描述（Description）

- 可选；非空时长度 2-1024 字符。
- 不能包含控制字符。

## 13. 调度权重（Weight）

- 整数，取值范围 0-100。
- 同一 BFE 集群下，全部分流目标（各子集群与 `GSLB_BLACKHOLE`）的权重之和必须等于 100。

# 字段命名规范

- 所有 JSON 字段名统一使用小写 + 下划线（snake_case），如 `cluster_name`、`mail_list`、`contact_person_list`。
- 响应包装字段 `ErrNum`、`ErrMsg`、`Data` 为历史约定的统一格式字段，保持不变。
- InnerAPI 导出给 BFE 数据面的配置文件（`server_data_conf`、`gslb.data`、`cluster_table.data`、`server_cert_conf`）复用 BFE 既有配置格式，字段名（如 `Version`、`HostTable`、`ClusterName`）为 BFE 强制规定，属显式例外。

---
