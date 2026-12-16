# 转发规则

## 1. 转发规则的模型

BFE的转发规则分为两张表：
- 基础转发表
- 高级转发表

转发规则的匹配顺序：
- 先匹配基础转发表
- 再匹配高级转发表

说明：
- 如果基础转发表为空，那么直接进入高级转发表匹配
- 转发规则中使用到的集群，必须是已经就绪的状态。否则API服务器拒绝本次提交

### 1.1 基础转发表

基础转发表：
- 指定域名和PATH，确定转发的目标集群
- 基础表可以满足简单场景的转发规则，转发规则匹配算法是O(LogN)
- 基础表由于不是线性匹配，所以表中规则的顺序与匹配并无直接关系

示例：

| 条件 | 目标集群 | 说明 |
| - | - | - |
| 域名: www.abc.com <br> Path: 无 | Cluster1 | 请求域名是 www.abc.com，则转发到 Cluster1 |
| 域名: www.xyz.com <br> Path: /path1 | Cluster2 | 请求域名是 www.xyz.com，并且 PATH 是 /path1，则转发到 Cluster2 |
| 域名: www.test1.com, www.test2.com <br> Path: /path2 | Cluster3 | 请求域名是 www.test1.com 或 www.test2， 并且 PATH 是/path2，则转发到 Cluster3 |
| 域名: www.xyz.com <br> Path: /path1,/path2 | Cluster4 | 请求域名是 www.xyz.com，并且 PATH 是 /path1 或/path3，则转发到 Cluster4 |
| 域名: a.com,b.com <br> Path: /path1,/path2 | Cluster5 | 请求域名是 a.com 或 b.com，并且 PATH 是 /path1 或/path2，则转发到 Cluster5 |
| 域名: www.xyz.com <br> Path: /path1 | GO_TO_ADVANCED_RULES | 请求域名是 www.xyz.com，并且 PATH 是 /path1，则直接跳转到高级转发表继续匹配 |

注：GO_TO_ADVANCED_RULES表示如果条件匹配，那么还需要进入高级转发规则表，做进一步的规则匹配，找到最合适的集群，下文还有详细的例子。

- 域名支持泛域名匹配
    - 例如：`*.abc.com`，可以匹配a.abc.com,b.abc.com等；但不支持a.b.abc.com
- PATH支持前缀匹配，例如：`/path1*`，可以匹配以下几种形式：
    - /path1
    - /path1/abc
    - /path1/a/b/c

### 1.2 高级转发表

高级转发表：
- 高级转发表是一个有序的列表，规则的先后顺序，与转发引擎执行的顺序相同
    - 规则匹配的时间复杂度是O(N)
- 表中每一条规则，都是用Condition元语编写的条件表达式，以及集群
- 高级转发表中，最后一条规则，必须是：`default_t()`，它表示缺省的转发规则
    - 当其他所有规则都不匹配时，无条件匹配default_t()的规则

| 条件 | 目标集群 | 说明 |
| - | - | - |
| req_host_in("www.xyz.com") && req_path_in("/path1") && req_cookie_value_in("key1", "value1", false) | Cluster1 | 请求域名是 www.xyz.com，请求 path 是 /path1，并且带有 cookie: key1=value1，则转发到 Cluster1 |
| req_host_in("www.xyz.com") && req_path_in("/path1") | Cluster2 | 请求域名是 www.xyz.com，请求 path 是 /path1，则转发到 Cluster2 |
| default_t() | Cluster3 | 其他情况下，一律进入 Cluster3 |

### 1.3 组合使用

- 基础表可以处理大多数简单的转发规则需求
- 高级表可以非常自由的指定流量特征，实现更复杂的转发

典型场景：灰度发布
- 常规流量使用域名：domain1访问，进入当前服务集群clusterA
- 测试流量使用域名：domain1 加上一个 cookie 值访问，进入一个测试集群clusterB

以上需求的配置方法：
- 基础表中配置规则：
    - [条件:domain1，目标集群:GO_TO_ADVANCED_RULES]
- 高级表中配置规则：
    - [条件:req_host_in("www.xyz.com") && req_cookie_value_in("key1", "value1", false)，目标集群:clusterB]
    - [条件:req_host_in("www.xyz.com")，目标集群:clusterA]

配置解释：
- 基础规则表中，匹配domain1，GO_TO_ADVANCED_RULES会将流程直接转到高级转发规则表，进一步匹配
- 高级转发规则表中，带有cookie匹配的规则在前面，所以如果是测试流量，会被命中，进入测试集群 clusterB
- 如果请求是常规流量，不带有 cookie，则会匹配下一条转发规则，进入常规集群 clusterA

## 2. 数据模型

**基础转发规则（BasicRouteRule）**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `host_names` | []string | N | 域名列表 | 可选；元素类型为 [DomainName](../README.md#9-域名domainname)；支持泛域名匹配（单级通配，如`*.abc.com`） |
| `paths` | []string | N | 路径列表 | 可选；每个元素以`/`开头；支持前缀匹配（后缀`*`，如`/path1*`） |
| `cluster_name` | string | Y | 目标集群 | 必填；取值为`GO_TO_ADVANCED_RULES`（跳转高级转发表）或类型为 [ClusterName](../README.md#5-集群名称clustername) 的已就绪集群名 |
| `description` | string | N | 描述 | 可选；类型为 Description |

**高级转发规则（AdvanceRouteRule）**

| 字段 | 类型 | 必填 | 说明 | 合法性条件 |
| - | - | - | - | - |
| `name` | string | N | 规则名字 | 可选；非空时长度 1-255 字符；同一产品线内唯一 |
| `description` | string | N | 描述 | 可选；类型为 Description |
| `expression` | string | Y | 条件表达式 | 必填；长度 1-4096 字符；须为可编译的BFE条件表达式（可用`/expression/verify`预校验） |
| `cluster_name` | string | Y | 目标集群 | 必填；类型为 [ClusterName](../README.md#5-集群名称clustername)；必须引用已就绪的集群 |

**约束**

- 高级转发表中，最后一条规则的表达式必须是`default_t()`。

## 3. 接口清单

### 3.1 更新转发规则

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 整体更新转发列表 | - |
| 端点 | /products/{product_name}/routes | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| basic_forward_rules | []object | 基础规则列表 | N | - | 元素类型为BasicRouteRule；元素不能为null |
| forward_rules | []object | 高级规则列表 | N | 如果存在，最后一条规则的表达式必须是default_t() | 元素类型为AdvanceRouteRule；元素不能为null |

**HTTP BODY参数示例**

```json
{
    "basic_forward_rules": [
        {
            "host_names": ["a.com"],
            "paths": [
                "/aaa",
                "/abc"
            ],
            "cluster_name": "GO_TO_ADVANCED_RULES",
            "description": ""
        }
    ],
    "forward_rules": [
        {
            "name": "rule1",
            "description": "",
            "expression": "req_host_in(\"b.com\")",
            "cluster_name": "Cluster1"
        },
        {
            "name": "default",
            "description": "",
            "expression": "default_t()",
            "cluster_name": "Cluster2"
        }
    ]
}
```

**执行逻辑**

1. 校验参数合法性（规则引用的集群必须已就绪；高级规则最后一条必须是default_t()）。
2. 整体更新产品线的转发规则。
3. 返回更新后的转发规则。

**返回数据（Data内容）**

同输入参数结构。

**成功返回示例**

```json
{
    "ErrNum": 200,
    "ErrMsg": "success",
    "Data": {
        "basic_forward_rules": [
            {
                "host_names": ["a.com"],
                "paths": [
                    "/aaa",
                    "/abc"
                ],
                "cluster_name": "GO_TO_ADVANCED_RULES",
                "description": ""
            }
        ],
        "forward_rules": [
            {
                "name": "rule1",
                "description": "",
                "expression": "req_host_in(\"b.com\")",
                "cluster_name": "Cluster1"
            },
            {
                "name": "default",
                "description": "",
                "expression": "default_t()",
                "cluster_name": "Cluster2"
            }
        ]
    }
}
```

### 3.2 获取转发规则列表

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 获取产品线的转发规则列表 | - |
| 端点 | /products/{product_name}/routes | - |
| 版本 | v1 | - |
| method | GET | - |

**输入参数（URI）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| product_name | string | 产品线名字 | Y | - | 必填；类型为 [ProductName](../README.md#6-产品线名称productname)；必须引用已存在的产品线 |

**执行逻辑**

1. 查询产品线的转发规则。
2. 返回转发规则列表。

**返回数据（Data内容）**

同3.1更新转发规则。

**成功返回示例**

同3.1更新转发规则成功返回示例。

### 3.3 校验条件表达式

**基本信息**

| 项目 | 值 | 说明 |
| - | - | - |
| 含义 | 校验条件表达式的合法性 | - |
| 端点 | /expression/verify | - |
| 版本 | v1 | - |
| method | PATCH | - |

**输入参数（Body）**

| 参数名 | 类型 | 参数含义 | 必填 | 补充描述 | 合法性条件 |
| - | - | - | - | - | - |
| expression | string | 条件表达式 | Y | - | 必填；长度 1-4096 字符；须为可编译的BFE条件表达式 |

**HTTP BODY参数示例**

```json
{
    "expression": "req_host_in(\"b.com\")"
}
```

**执行逻辑**

1. 校验表达式是否为合法的BFE条件表达式。
2. 表达式合法时返回成功（Data为null）；表达式非法时调用失败。

**返回数据（Data内容）**

表达式合法时，Data为null；表达式非法时，调用失败，返回码为非200。

---
