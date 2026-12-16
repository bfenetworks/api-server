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

// Package innerapi 定义 InnerAPI 导出配置的 schema，
// 根据 api-server/docs/zh_cn/inner_api 编写。
package innerapi

import "github.com/bfenetworks/api-server/test/integration/testutil"

// ServerDataConfSchema server_data_conf 顶层结构 schema
var ServerDataConfSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "HostTable", "RouteTable", "ClusterConf"},
	Fields: map[string]testutil.FieldSpec{
		"Version":     {Type: testutil.TypeString},
		"HostTable":   {Type: testutil.TypeObject, Nested: HostTableSchema},
		"RouteTable":  {Type: testutil.TypeObject, Nested: RouteTableSchema},
		"ClusterConf": {Type: testutil.TypeObject, Nested: ClusterConfSchema},
	},
}

// HostTableSchema HostTable 结构 schema
var HostTableSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "DefaultProduct", "Hosts", "HostTags"},
	Fields: map[string]testutil.FieldSpec{
		"Version":        {Type: testutil.TypeString},
		"DefaultProduct": {Type: testutil.TypeString},
		"Hosts":          {Type: testutil.TypeObject},
		"HostTags":       {Type: testutil.TypeObject},
	},
}

// RouteTableSchema RouteTable 结构 schema
var RouteTableSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "BasicRule", "ProductRule"},
	Fields: map[string]testutil.FieldSpec{
		"Version":     {Type: testutil.TypeString},
		"BasicRule":   {Type: testutil.TypeObject},
		"ProductRule": {Type: testutil.TypeObject},
	},
}

// ClusterConfSchema ClusterConf 结构 schema
var ClusterConfSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "Config"},
	Fields: map[string]testutil.FieldSpec{
		"Version": {Type: testutil.TypeString},
		"Config":  {Type: testutil.TypeObject},
	},
}

// ClusterTableSchema cluster_table.data 导出 schema
var ClusterTableSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "Config"},
	Fields: map[string]testutil.FieldSpec{
		"Version": {Type: testutil.TypeString},
		"Config":  {Type: testutil.TypeObject},
	},
}

// GSLBSchema gslb.data 导出 schema
var GSLBSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "Hostname", "Ts", "Clusters"},
	Fields: map[string]testutil.FieldSpec{
		"Version":  {Type: testutil.TypeString},
		"Hostname": {Type: testutil.TypeString},
		"Ts":       {Type: testutil.TypeString},
		"Clusters": {Type: testutil.TypeObject},
	},
}

// ServerCertConfSchema server_cert_conf 导出 schema
var ServerCertConfSchema = &testutil.ObjectSchema{
	Required: []string{"Version", "Config"},
	Fields: map[string]testutil.FieldSpec{
		"Version": {Type: testutil.TypeString},
		"Config":  {Type: testutil.TypeObject, Nested: ServerCertConfMapSchema},
	},
}

// ServerCertConfMapSchema Config 结构 schema
var ServerCertConfMapSchema = &testutil.ObjectSchema{
	Required: []string{"Default", "CertConf"},
	Fields: map[string]testutil.FieldSpec{
		"Default":  {Type: testutil.TypeString},
		"CertConf": {Type: testutil.TypeObject},
	},
}
