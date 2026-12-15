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

---
