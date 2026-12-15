# Inner API 接口定义

本目录包含 Inner API v1 的接口定义，按模块拆分为独立文件。

## 全局约定

所有接口的通用信息（URL 格式、鉴权方式、返回值格式、版本控制机制）见 [00-common.md](./00-common.md)。

## 模块接口定义

| 模块 | 文档 |
|------|------|
| 通用说明 | [00-common.md](./00-common.md) |
| /configs/tls_conf/server_data_conf | [server-data-conf.md](./server-data-conf.md) |
| /configs/gslb_data/gslb | [gslb.md](./gslb.md) |
| /configs/gslb_data/cluster_table | [cluster-table.md](./cluster-table.md) |
| /configs/protocol/server_cert_conf | [server-cert-conf.md](./server-cert-conf.md) |
| /configs/extra_files | [extra-files.md](./extra-files.md) |
