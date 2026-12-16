// Copyright (c) 2026 The BFE Authors.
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

package xreq_test

import (
	"testing"

	"github.com/bfenetworks/api-server/lib/xreq"
)

func TestValidateUserName(t *testing.T) {
	type param struct {
		Name string `validate:"required,username"`
	}
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"正常", "user_demo", false},
		{"单字符", "a", false},
		{"含点", "user.demo", false},
		{"含空格", "user demo", true},
		{"首字符为点", ".user", true},
		{"尾字符为下划线", "user_", true},
		{"尾字符为连字符", "user-", true},
		{"超长", string(make([]byte, 0)) + repeat("a", 65), true},
		{"空", "", true},
		{"含斜杠", "user/demo", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := xreq.Validate(&param{Name: tt.value})
			if tt.wantErr && err == nil {
				t.Fatalf("want error for %q, got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("want pass for %q, got %v", tt.value, err)
			}
		})
	}
}

func TestValidatePassword(t *testing.T) {
	type param struct {
		Password string `validate:"required,password"`
	}
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"正常", "password123", false},
		{"8字节边界", "12345678", false},
		{"过短", "1234567", true},
		{"72字节边界", repeat("a", 72), false},
		{"超长", repeat("a", 73), true},
		{"含空格", "pass word1", true},
		{"含换行", "password\n1", true},
		{"含制表符", "password\t1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := xreq.Validate(&param{Password: tt.value})
			if tt.wantErr && err == nil {
				t.Fatalf("want error for %q, got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("want pass for %q, got %v", tt.value, err)
			}
		})
	}
}

func TestValidateProductName(t *testing.T) {
	type param struct {
		Name string `validate:"required,pname"`
	}
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{"正常", "product-demo", false},
		{"含下划线", "product_demo", false},
		{"单字符", "p", true},
		{"含大写", "Product", true},
		{"含点", "product.demo", true},
		{"首字符为连字符", "-product", true},
		{"尾字符为下划线", "product_", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := xreq.Validate(&param{Name: tt.value})
			if tt.wantErr && err == nil {
				t.Fatalf("want error for %q, got nil", tt.value)
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("want pass for %q, got %v", tt.value, err)
			}
		})
	}
}

func TestValidateSubClusterName(t *testing.T) {
	type param struct {
		Name string `validate:"required,scname"`
	}
	for _, tt := range []struct {
		value   string
		wantErr bool
	}{
		{"sub-cluster1", false},
		{"sub_cluster", false},
		{"Sub", true},
		{"s", true},
		{"sub.cluster", true},
		{"-sub", true},
	} {
		err := xreq.Validate(&param{Name: tt.value})
		if tt.wantErr != (err != nil) {
			t.Fatalf("scname(%q): wantErr=%v, err=%v", tt.value, tt.wantErr, err)
		}
	}
}

func TestValidateClusterName(t *testing.T) {
	type param struct {
		Name string `validate:"required,cname"`
	}
	for _, tt := range []struct {
		value   string
		wantErr bool
	}{
		{"bfe-cluster1.sk", false},
		{"news_static", false},
		{"a", false},
		{"bfe cluster", true},
		{".bfe", true},
		{"bfe/", true},
	} {
		err := xreq.Validate(&param{Name: tt.value})
		if tt.wantErr != (err != nil) {
			t.Fatalf("cname(%q): wantErr=%v, err=%v", tt.value, tt.wantErr, err)
		}
	}
}

func TestValidateDomain(t *testing.T) {
	type param struct {
		Name string `validate:"required,domain"`
	}
	for _, tt := range []struct {
		value   string
		wantErr bool
	}{
		{"www.example.com", false},
		{"*.abc.com", false},
		{"a.b.abc.com", false},
		{"x" + repeat("a", 250) + ".com", true}, // >255
		{"-bad.com", true},
		{"bad-.com", true},
		{"bad..com", true},
		{"*.*.com", true},
		{"", true},
	} {
		err := xreq.Validate(&param{Name: tt.value})
		if tt.wantErr != (err != nil) {
			t.Fatalf("domain(%q): wantErr=%v, err=%v", tt.value, tt.wantErr, err)
		}
	}
}

func TestValidateHostName(t *testing.T) {
	type param struct {
		Name string `validate:"required,hostname"`
	}
	for _, tt := range []struct {
		value   string
		wantErr bool
	}{
		{"hostname1", false},
		{"host-01.ab.com", false},
		{"10.70.29.3", false},
		{"::1", false},
		{"h", true},          // 标签长度≥2
		{"host-01.a.com", true}, // 单字符标签
		{"-host", true},
		{"host-", true},
	} {
		err := xreq.Validate(&param{Name: tt.value})
		if tt.wantErr != (err != nil) {
			t.Fatalf("hostname(%q): wantErr=%v, err=%v", tt.value, tt.wantErr, err)
		}
	}
}

func TestValidateExpiredDate(t *testing.T) {
	type param struct {
		Date string `validate:"required,expdate"`
	}
	for _, tt := range []struct {
		value   string
		wantErr bool
	}{
		{"2030-01-01 00:00:00", false},
		{"2021-08-23 16:02:31", false},
		{"2030-01-01", true},
		{"2030-13-01 00:00:00", true},
		{"not-a-date", true},
	} {
		err := xreq.Validate(&param{Date: tt.value})
		if tt.wantErr != (err != nil) {
			t.Fatalf("expdate(%q): wantErr=%v, err=%v", tt.value, tt.wantErr, err)
		}
	}
}

func TestValidatePortDive(t *testing.T) {
	type param struct {
		Ports map[string]int `validate:"required,min=1,dive,keys,portname,endkeys,min=1,max=65535"`
	}
	// 合法
	if err := xreq.Validate(&param{Ports: map[string]int{"Default": 80, "tls_port-1": 443}}); err != nil {
		t.Fatalf("want pass, got %v", err)
	}
	// 非法端口名
	if err := xreq.Validate(&param{Ports: map[string]int{"bad name": 80}}); err == nil {
		t.Fatal("want error for bad port name")
	}
	// 端口越界
	if err := xreq.Validate(&param{Ports: map[string]int{"Default": 0}}); err == nil {
		t.Fatal("want error for port 0")
	}
	if err := xreq.Validate(&param{Ports: map[string]int{"Default": 65536}}); err == nil {
		t.Fatal("want error for port 65536")
	}
}

func TestIsValidPoolNameSegment(t *testing.T) {
	for _, tt := range []struct {
		value string
		want  bool
	}{
		{"pool1", true},
		{"instance_pool2", true},
		{"pool-a1", true},
		{"p", false},
		{"Pool", false},
		{"pool.x", false},
		{"-pool", false},
		{"pool-", false},
	} {
		if got := xreq.IsValidPoolNameSegment(tt.value); got != tt.want {
			t.Fatalf("IsValidPoolNameSegment(%q) = %v, want %v", tt.value, got, tt.want)
		}
	}
}

func repeat(s string, n int) string {
	out := ""
	for i := 0; i < n; i++ {
		out += s
	}
	return out
}
