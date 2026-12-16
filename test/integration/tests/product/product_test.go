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

package product

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestProductLifecycle(t *testing.T) {
	name := testutil.UniqueName("product")

	resp := client.Post(t, "/open-api/v1/products", map[string]interface{}{
		"name":                name,
		"description":         "integration test product",
		"mail_list":           []string{"op@bfenetwork.com"},
		"phone_list":          []string{"13512341234"},
		"contact_person_list": []string{"manager@bfenetwork.com"},
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "name", name)
	testutil.AssertDataFieldEquals(t, resp, "description", "integration test product")

	// duplicate -> 555；回读零变更
	resp = client.Post(t, "/open-api/v1/products", map[string]interface{}{"name": name})
	testutil.AssertErrCode(t, resp, 555)
	resp = client.Get(t, "/open-api/v1/products/"+name)
	testutil.AssertDataFieldEquals(t, resp, "description", "integration test product")

	// list (build-in BFE excluded)
	resp = client.Get(t, "/open-api/v1/products")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// get one
	resp = client.Get(t, "/open-api/v1/products/"+name)
	testutil.AssertSuccess(t, resp)

	// update：部分更新语义，省略字段保持原值
	resp = client.Patch(t, "/open-api/v1/products/"+name, map[string]interface{}{
		"description": "updated",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "description", "updated")
	resp = client.Get(t, "/open-api/v1/products/"+name)
	var got map[string]interface{}
	if err := json.Unmarshal(resp.Data, &got); err != nil {
		t.Fatalf("unmarshal product failed: %v", err)
	}
	if fmt.Sprintf("%v", got["mail_list"]) != "[op@bfenetwork.com]" ||
		fmt.Sprintf("%v", got["phone_list"]) != "[13512341234]" {
		t.Fatalf("omitted fields must keep original value, got %v", got)
	}

	// delete
	resp = client.Delete(t, "/open-api/v1/products/"+name)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/products")
	testutil.AssertListLen(t, resp, 0)
}

func TestProductCreateTableCases(t *testing.T) {
	tests := []struct {
		name     string
		body     map[string]interface{}
		wantCode int
	}{
		{"缺少name", map[string]interface{}{"description": "x"}, 422},
		{"name过短", map[string]interface{}{"name": "x"}, 422},
		{"正常创建", map[string]interface{}{
			"name":                testutil.UniqueName("p"),
			"mail_list":           []string{"op@bfenetwork.com"},
			"phone_list":          []string{"13512341234"},
			"contact_person_list": []string{"manager@bfenetwork.com"},
		}, 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := client.Post(t, "/open-api/v1/products", tt.body)
			testutil.AssertErrCode(t, resp, tt.wantCode)
		})
	}
}

func TestProductBuildinProtected(t *testing.T) {
	resp := client.Delete(t, "/open-api/v1/products/BFE")
	if resp.ErrNum == 200 {
		t.Fatalf("want build-in product protected, got %s", resp)
	}

	resp = client.Patch(t, "/open-api/v1/products/BFE", map[string]interface{}{"description": "x"})
	if resp.ErrNum == 200 {
		t.Fatalf("want build-in product update rejected, got %s", resp)
	}
}

func TestProductListFilterByCluster(t *testing.T) {
	// list filter params accepted
	resp := client.Get(t, "/open-api/v1/products?cluster=nothing")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 0)
}
