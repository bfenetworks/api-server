# sys-design 文档索引

本目录存放 `api-server`（BFE 控制面核心组件）的系统级设计文档，覆盖总体架构、接口层、模型层、存储层、数据库设计以及关键模块的细节设计。

---

## 一、总体与分层设计

| 文档名称 | 相对路径 | 摘要说明 |
|---------|---------|---------|
| 总体设计文档 | [总体设计文档.md](./总体设计文档.md) | 描述 `api-server` 在 BFE 控制面中的定位、功能范围、三层架构（接口层/模型层/存储层）、组件交互关系、核心数据流以及 OpenAPI 与 InnerAPI 的职责划分。 |
| 接口层设计文档 | [接口层设计文档.md](./接口层设计文档.md) | 描述 OpenAPI（`/open-api/v1`）与 InnerAPI（`/inner-api/v1`）的路由组织、`xreq.Endpoint` 抽象、中间件链（Recovery/Logger/CORS/ProductProbe/UserProbe）、子包划分、统一响应格式与典型接口实现模式。 |
| 模型层设计文档 | [模型层设计文档.md](./模型层设计文档.md) | 描述 `model/` 各子包职责、Manager + Storager 接口分层模式、`itxn.TxnStorager` 事务管理、Param/Filter 约定以及产品/集群/路由/证书/认证各业务模型的交互方式。 |
| 存储层设计文档 | [存储层设计文档.md](./存储层设计文档.md) | 描述 `storage/rdb` 的分包结构、通用 DAO 设计模式、事务与连接管理以及 Storage 实现如何向上暴露接口供模型层调用。 |
| 数据库设计文档 | [数据库设计文档.md](./数据库设计文档.md) | 描述 `db_ddl.sql` 中全部 15 张持久化表的字段、约束、索引以及表间逻辑关系，覆盖基础配置（BFE集群/产品线/域名）、集群（集群/流量调度/子集群/实例池）、路由（基础/高级规则、用例）、证书、附加文件、版本控制和认证授权等模块。 |

---

## 二、细节设计（details/）

| 文档名称 | 相对路径 | 摘要说明 |
|---------|---------|---------|
| 认证授权机制 | [details/认证授权机制.md](./details/认证授权机制.md) | 描述 `model/iauth` 的认证授权设计：用户与Token共用`users`表、四种认证方式（Password/Session/Token/Skip）、三种Scope（System/Product/Support）、Feature-Action权限模型、Visitor抽象、session key生命周期、产品线授权绑定以及中间件集成与数据库表设计。 |
| InnerAPI配置导出与版本控制 | [details/InnerAPI配置导出与版本控制.md](./details/InnerAPI配置导出与版本控制.md) | 描述面向 BFE/Conf Agent 的 InnerAPI 配置导出机制：`VersionControlManager` 的 MD5 内容签名比对、版本号生成规则（`YYYYMMDDHHMMSS`）、`config_versions` 表持久化、4+1 类配置导出主题（route_rule/cluster_table/gslb.{bfe_cluster}/certificate/extra_files）、增量同步流程以及各导出数据结构（server_data_conf/gslb.data/cluster_table.data/server_cert_conf）的生成逻辑。 |

---

## 三、阅读建议

1. **快速建立全局认知**：先阅读《总体设计文档.md》。
2. **理解代码分层**：依次阅读《接口层设计文档.md》《模型层设计文档.md》《存储层设计文档.md》。
3. **查看具体表结构**：参考《数据库设计文档.md》。
4. **深入关键模块**：根据关注领域选择 `details/` 下的细节文档。

相关接口定义文档见 [open_api](../open_api/README.md) 与 [inner_api](../inner_api/README.md)。
