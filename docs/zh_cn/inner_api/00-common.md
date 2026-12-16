# 通用说明

## 1. 基本信息

| 项目 | 值 | 说明 |
| - | - | - |
| URL格式 | http://api_server:port/inner-api/v1/{endpoint}?{arg=value} | 例：http://127.0.0.1:8086/inner-api/v1/configs/tls_conf/server_data_conf |
| 版本 | v1 | - |
| 鉴权方式 | SessionKey / Token | HTTP Authorization Header，同 [OpenAPI鉴权机制](../open_api/README.md)；调用方须具有导出（Support）scope |

Inner API 供 BFE 数据面模块（如 Conf Agent）从控制面拉取配置数据，接口为只读导出（GET）。

## 2. 返回值格式

所有Inner API的返回值格式：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": json_object
}
```

**字段说明**

| 字段 | 类型 | 说明 |
| - | - | - |
| ErrNum | int | 返回码，200表示成功 |
| ErrMsg | string | 文本消息，成功时为"success"，失败时为错误信息 |
| Data | object | 返回的配置数据；配置未变化时不返回该字段（视为null）；调用失败时为null |

错误码与 [OpenAPI](../open_api/README.md) 一致：

| 错误码 | 含义 |
| - | - |
| 401 | 鉴权失败（SessionKey/Token无效或已过期） |
| 402 | 没有调用权限（不具有导出scope） |
| 404 | 导出的对象不存在 |
| 422 | 参数不合法 |
| 500 | 其他业务逻辑错误 |

## 3. 版本控制机制

除 [/configs/extra_files](./extra-files.md) 外，所有导出接口支持`version`查询参数：

- **首次拉取**：不传`version`或传空字符串，返回完整配置
- **增量拉取**：传入上次返回的`version`，若配置未变化，响应不携带`Data`字段（视为null）
- **配置变化**：返回新的配置数据和新的`version`

**版本号规则**

- 版本号为14位时间戳字符串，格式`YYYYMMDDHHMMSS`（如 `20211201120000`）；传入时须为该格式
- 控制面对导出内容计算签名，内容未变化时复用上次导出的版本号；内容变化时生成新的版本号
- 每个配置主题（route_rule、cluster_table、gslb.{bfe_cluster}、certificate）独立维护版本号
- `version`与服务端当前版本一致时不返回`Data`；不一致或未传时按全量配置返回（服务端不做版本号存在性校验）

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/tls_conf/server_data_conf?version=00010101000000" \
  -H "Authorization: Token TOKEN_STRING"
```

## 4. 公共参数类型

InnerAPI 参数类型复用 [OpenAPI 公共参数类型定义](../open_api/README.md#公共参数类型)：

| 参数 | 类型 | 说明 |
| - | - | - |
| version | string | 导出配置版本号，格式`YYYYMMDDHHMMSS`，规则见上节 |
| bfe_cluster | [ClusterName](../open_api/README.md#5-集群名称clustername) | BFE集群名，仅 `/configs/gslb_data/gslb` 使用 |
| file_name | string | 附加配置文件名，仅 `/configs/extra_files/{file_name}` 使用：非空，长度 1-255 字符，不得包含 `..` 与路径分隔符（`/`、`\`），必须引用已存在的附加配置文件 |

---
