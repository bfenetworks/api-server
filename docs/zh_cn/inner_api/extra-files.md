# extra_files 接口

## 1. 接口信息

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 导出附加配置文件 | 按文件名返回附加配置文件的原始内容，供 BFE 模块加载自定义配置文件 |
| 端点 | /configs/extra_files/{file_name} | 路径前缀匹配，`file_name`为路径中`extra_files/`之后的部分 |
| Method | GET | - |
| 鉴权 | `FeatureExtraFile + ActionExport` | 需要具有导出（Support）scope |

说明：本接口不支持`version`参数，无版本控制机制。

## 2. 请求参数

**URI 参数**

| 参数名 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| file_name | string | 是 | 附加配置文件名 | 必填；非空；长度 1-255 字符；不得包含 `..` 与路径分隔符（`/`、`\`）；必须引用已存在的附加配置文件，否则返回404 |

**请求示例**

```shell
curl -X GET "http://api-server:port/inner-api/v1/configs/extra_files/module.data" \
  -H "Authorization: Token TOKEN_STRING"
```

## 3. 返回数据结构

成功时直接返回文件的原始内容（字节流），响应头`Content-Type: application/octet-stream`，不是JSON包装格式：

```
{附加配置文件的原始内容}
```

说明：与其他Inner API不同，本接口成功时不返回`{"ErrNum":...,"Data":...}`包装结构。

**失败返回**

调用失败（如文件不存在）时返回统一错误格式：

```json
{
    "ErrNum": 404,
    "ErrMsg": "Record Not Exist: ..."
}
```

---
