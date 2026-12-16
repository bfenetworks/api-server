# server_cert_conf 接口

## 1. 接口信息

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 导出 BFE 服务端证书配置 | 供 BFE `tls_conf/server_cert_conf` 使用，返回全部证书的证书/私钥文件路径及默认证书 |
| 端点 | /configs/protocol/server_cert_conf | - |
| Method | GET | - |
| 鉴权 | `FeatureCert + ActionExport` | 需要具有导出（Support）scope |

## 2. 请求参数

**Query 参数**

| 参数名 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| version | string | 否 | 上次返回的版本号，用于增量同步 | 可选；格式 `YYYYMMDDHHMMSS`；未传或为空按首次拉取（全量）；与服务端当前版本一致时不返回 `Data`；其余情况返回全量配置（服务端不校验版本号存在性） |

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/protocol/server_cert_conf?version=00010101000000" \
  -H "Authorization: Token TOKEN_STRING"
```

## 3. 返回数据结构

与 BFE 动态配置文件 `server_cert_conf` 格式保持一致：

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "Version": "20211201120000",
        "Config": {
            "Default": "cert_demo",
            "CertConf": {
                "cert_demo": {
                    "ServerCertFile": "tls_conf_20211201120000/cert_demo.crt",
                    "ServerKeyFile": "tls_conf_20211201120000/cert_demo.key",
                    "OcspResponseFile": ""
                }
            }
        }
    }
}
```

**字段说明**

| 字段 | 类型 | 说明 |
| - | - | - |
| Version | string | 配置版本号，格式`YYYYMMDDHHMMSS` |
| Config | object | 证书配置 |
| Config.Default | string | 默认证书名，对应OpenAPI中`is_default=true`的证书；全局有且只有一个默认证书 |
| Config.CertConf | object | 证书名到证书配置的映射，包含系统中全部证书 |

**CertConf 元素结构**

| 字段 | 类型 | 说明 |
| - | - | - |
| ServerCertFile | string | 服务端证书文件路径；导出时按`tls_conf_{version}/`前缀重写，实际证书文件由 Conf Agent 根据版本拉取 |
| ServerKeyFile | string | 服务端私钥文件路径；同样按版本前缀重写 |
| OcspResponseFile | string | OCSP响应文件路径，当前固定为空串 |

说明：证书文件内容与证书元数据（OpenAPI [证书](../open_api/global/certificate.md)）一一对应，`cert_file_content`/`key_file_content` 不通过本接口返回。

## 4. 配置未变化返回示例

```json
{
    "ErrNum": 200,
    "ErrMsg": "success"
}
```

说明：配置未变化时，响应不携带`Data`字段（视为null）。

---
