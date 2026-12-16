// Copyright (c) 2021 The BFE Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package openapi 定义 OpenAPI v1 各接口返回值的 schema。
// schema 根据 api-server/docs/zh_cn/open_api 编写，在集成测试中严格校验
// 接口返回字段的存在性与类型。
package openapi

import "github.com/bfenetworks/api-server/test/integration/testutil"

// ---------- 产品线 ----------

// ProductSchema 产品线 schema
var ProductSchema = &testutil.ObjectSchema{
	Required: []string{"name", "description", "mail_list", "phone_list", "contact_person_list"},
	Fields: map[string]testutil.FieldSpec{
		"name":                {Type: testutil.TypeString},
		"description":         {Type: testutil.TypeString},
		"mail_list":           {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"phone_list":          {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"contact_person_list": {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"id":                  {Type: testutil.TypeInt},
	},
}

// ---------- BFE集群 ----------

// BFEClusterSchema BFE集群 schema
var BFEClusterSchema = &testutil.ObjectSchema{
	Required: []string{"name", "pool"},
	Fields: map[string]testutil.FieldSpec{
		"name": {Type: testutil.TypeString},
		"pool": {Type: testutil.TypeString},
	},
}

// ---------- 实例池 ----------

// InstanceSchema 实例元素 schema
var InstanceSchema = &testutil.ObjectSchema{
	Required: []string{"hostname", "ip", "weight", "ports", "tags"},
	Fields: map[string]testutil.FieldSpec{
		"hostname": {Type: testutil.TypeString},
		"ip":       {Type: testutil.TypeString},
		"weight":   {Type: testutil.TypeInt},
		"ports":    {Type: testutil.TypeObject},
		"tags":     {Type: testutil.TypeObject},
	},
}

// PoolSchema 实例池 schema
var PoolSchema = &testutil.ObjectSchema{
	Required: []string{"name", "instances"},
	Fields: map[string]testutil.FieldSpec{
		"name":      {Type: testutil.TypeString},
		"instances": {Type: testutil.TypeArray, Elem: InstanceSchema},
	},
}

// ---------- 域名 ----------

// DomainUseStatusSchema 域名使用情况 schema
var DomainUseStatusSchema = &testutil.ObjectSchema{
	Required: []string{"be_used"},
	Optional: []string{"dep_type", "dep_name"},
	Fields: map[string]testutil.FieldSpec{
		"be_used":  {Type: testutil.TypeBool},
		"dep_type": {Type: testutil.TypeString},
		"dep_name": {Type: testutil.TypeString},
	},
}

// ---------- 子集群 ----------

// SubClusterSchema 子集群 schema
var SubClusterSchema = &testutil.ObjectSchema{
	Required: []string{"name", "instance_pool", "ready", "description"},
	Optional: []string{"product_name"},
	Fields: map[string]testutil.FieldSpec{
		"name":          {Type: testutil.TypeString},
		"instance_pool": {Type: testutil.TypeString},
		"ready":         {Type: testutil.TypeBool},
		"description":   {Type: testutil.TypeString},
		"product_name":  {Type: testutil.TypeString},
	},
}

// ---------- 集群 ----------

// ConnectionSchema 连接设置 schema
var ConnectionSchema = &testutil.ObjectSchema{
	Required: []string{"max_idle_conn_per_rs", "cancel_on_client_close"},
	Fields: map[string]testutil.FieldSpec{
		"max_idle_conn_per_rs":   {Type: testutil.TypeInt},
		"cancel_on_client_close": {Type: testutil.TypeBool},
	},
}

// RetriesSchema 重试设置 schema
var RetriesSchema = &testutil.ObjectSchema{
	Required: []string{"max_retry_in_subcluster", "max_retry_cross_subcluster"},
	Fields: map[string]testutil.FieldSpec{
		"max_retry_in_subcluster":    {Type: testutil.TypeInt},
		"max_retry_cross_subcluster": {Type: testutil.TypeInt},
	},
}

// BuffersSchema 缓冲设置 schema
var BuffersSchema = &testutil.ObjectSchema{
	Required: []string{"req_write_buffer_size"},
	Fields: map[string]testutil.FieldSpec{
		"req_write_buffer_size": {Type: testutil.TypeInt},
	},
}

// TimeoutsSchema 超时设置 schema
var TimeoutsSchema = &testutil.ObjectSchema{
	Required: []string{"timeout_conn_serv", "timeout_response_header", "timeout_readbody_client", "timeout_read_client_again", "timeout_write_client"},
	Fields: map[string]testutil.FieldSpec{
		"timeout_conn_serv":         {Type: testutil.TypeInt},
		"timeout_response_header":   {Type: testutil.TypeInt},
		"timeout_readbody_client":   {Type: testutil.TypeInt},
		"timeout_read_client_again": {Type: testutil.TypeInt},
		"timeout_write_client":      {Type: testutil.TypeInt},
	},
}

// BasicSchema 集群基本参数 schema
var BasicSchema = &testutil.ObjectSchema{
	Required: []string{"connection", "retries", "buffers", "timeouts"},
	Fields: map[string]testutil.FieldSpec{
		"connection": {Type: testutil.TypeObject, Nested: ConnectionSchema},
		"retries":    {Type: testutil.TypeObject, Nested: RetriesSchema},
		"buffers":    {Type: testutil.TypeObject, Nested: BuffersSchema},
		"timeouts":   {Type: testutil.TypeObject, Nested: TimeoutsSchema},
	},
}

// StickySessionsSchema 会话保持 schema
var StickySessionsSchema = &testutil.ObjectSchema{
	Required: []string{"session_sticky_type", "hash_strategy", "hash_header"},
	Fields: map[string]testutil.FieldSpec{
		"session_sticky_type": {Type: testutil.TypeString, Enum: []interface{}{"INSTANCE", "SUB_CLUSTER"}},
		"hash_strategy":       {Type: testutil.TypeString, Enum: []interface{}{"CLIENT_IP_ONLY", "CLIENT_ID_ONLY", "CLIENT_ID_PREFERED"}},
		"hash_header":         {Type: testutil.TypeString},
	},
}

// PassiveHealthCheckSchema 被动健康检查 schema
var PassiveHealthCheckSchema = &testutil.ObjectSchema{
	Required: []string{"interval", "failnum", "host", "uri", "statuscode"},
	Optional: []string{"schema"},
	Fields: map[string]testutil.FieldSpec{
		"interval":   {Type: testutil.TypeInt},
		"failnum":    {Type: testutil.TypeInt},
		"host":       {Type: testutil.TypeString},
		"uri":        {Type: testutil.TypeString},
		"statuscode": {Type: testutil.TypeInt},
		"schema":     {Type: testutil.TypeString},
	},
}

// ClusterSchema 集群 schema
var ClusterSchema = &testutil.ObjectSchema{
	Required: []string{"name", "description", "basic", "sticky_sessions", "ready", "passive_health_check", "sub_clusters"},
	Optional: []string{"scheduler"},
	Fields: map[string]testutil.FieldSpec{
		"name":                 {Type: testutil.TypeString},
		"description":          {Type: testutil.TypeString},
		"basic":                {Type: testutil.TypeObject, Nested: BasicSchema},
		"sticky_sessions":      {Type: testutil.TypeObject, Nested: StickySessionsSchema},
		"ready":                {Type: testutil.TypeBool},
		"passive_health_check": {Type: testutil.TypeObject, Nested: PassiveHealthCheckSchema},
		"sub_clusters":         {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"scheduler":            {Type: testutil.TypeObject},
	},
}

// ---------- 流量调度 ----------

// TrafficSchedulerSchema 调度配置 schema（scheduler 为 BFE集群→子集群→权重矩阵）
var TrafficSchedulerSchema = &testutil.ObjectSchema{
	Required: []string{"cluster", "scheduler"},
	Fields: map[string]testutil.FieldSpec{
		"cluster":   {Type: testutil.TypeString},
		"scheduler": {Type: testutil.TypeObject},
	},
}

// ---------- 转发规则 ----------

// BasicRouteRuleSchema 基础转发规则 schema
var BasicRouteRuleSchema = &testutil.ObjectSchema{
	Required: []string{"host_names", "paths", "cluster_name", "description"},
	Fields: map[string]testutil.FieldSpec{
		"host_names":   {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"paths":        {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
		"cluster_name": {Type: testutil.TypeString},
		"description":  {Type: testutil.TypeString},
	},
}

// AdvanceRouteRuleSchema 高级转发规则 schema
var AdvanceRouteRuleSchema = &testutil.ObjectSchema{
	Required: []string{"name", "description", "expression", "cluster_name"},
	Fields: map[string]testutil.FieldSpec{
		"name":         {Type: testutil.TypeString},
		"description":  {Type: testutil.TypeString},
		"expression":   {Type: testutil.TypeString},
		"cluster_name": {Type: testutil.TypeString},
	},
}

// RouteRulesSchema 转发规则集合 schema
var RouteRulesSchema = &testutil.ObjectSchema{
	Required: []string{"basic_forward_rules", "forward_rules"},
	Fields: map[string]testutil.FieldSpec{
		"basic_forward_rules": {Type: testutil.TypeArray, Elem: BasicRouteRuleSchema},
		"forward_rules":       {Type: testutil.TypeArray, Elem: AdvanceRouteRuleSchema},
	},
}

// ---------- 证书 ----------

// CertificateSchema 证书 schema（不含文件内容）
var CertificateSchema = &testutil.ObjectSchema{
	Required: []string{"cert_name", "description", "is_default", "cert_file_name", "key_file_name", "expired_date"},
	Fields: map[string]testutil.FieldSpec{
		"cert_name":      {Type: testutil.TypeString},
		"description":    {Type: testutil.TypeString},
		"is_default":     {Type: testutil.TypeBool},
		"cert_file_name": {Type: testutil.TypeString},
		"key_file_name":  {Type: testutil.TypeString},
		"expired_date":   {Type: testutil.TypeString},
	},
}

// ---------- 认证授权 ----------

// UserSchema 用户 schema
var UserSchema = &testutil.ObjectSchema{
	Required: []string{"user_name", "is_admin"},
	Fields: map[string]testutil.FieldSpec{
		"user_name": {Type: testutil.TypeString},
		"is_admin":  {Type: testutil.TypeBool},
	},
}

// UserDetailSchema 用户详情 schema
var UserDetailSchema = &testutil.ObjectSchema{
	Required: []string{"user_name", "is_admin"},
	Optional: []string{"products"},
	Fields: map[string]testutil.FieldSpec{
		"user_name": {Type: testutil.TypeString},
		"is_admin":  {Type: testutil.TypeBool},
		"products":  {Type: testutil.TypeArray, Item: &testutil.FieldSpec{Type: testutil.TypeString}},
	},
}

// SessionKeySchema 会话密钥 schema
var SessionKeySchema = &testutil.ObjectSchema{
	Required: []string{"user_name", "session_key", "is_admin"},
	Fields: map[string]testutil.FieldSpec{
		"user_name":   {Type: testutil.TypeString},
		"session_key": {Type: testutil.TypeString},
		"is_admin":    {Type: testutil.TypeBool},
	},
}

// TokenCreatedSchema 创建Token返回 schema
var TokenCreatedSchema = &testutil.ObjectSchema{
	Required: []string{"token"},
	Fields: map[string]testutil.FieldSpec{
		"token": {Type: testutil.TypeString},
	},
}

// TokenSchema Token详情 schema
var TokenSchema = &testutil.ObjectSchema{
	Required: []string{"name", "scope", "token"},
	Optional: []string{"product_name"},
	Fields: map[string]testutil.FieldSpec{
		"name":         {Type: testutil.TypeString},
		"scope":        {Type: testutil.TypeString, Enum: []interface{}{"System", "Product", "Support"}},
		"token":        {Type: testutil.TypeString},
		"product_name": {Type: testutil.TypeString},
	},
}
