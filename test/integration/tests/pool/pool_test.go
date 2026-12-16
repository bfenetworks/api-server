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

package pool

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func demoInstance() map[string]interface{} {
	return map[string]interface{}{
		"hostname": "hostname1",
		"ip":       "10.70.29.3",
		"weight":   1,
		"ports":    map[string]int{"Default": 80},
		"tags":     map[string]string{"tag1": "val1"},
	}
}

func TestBFEPoolLifecycle(t *testing.T) {
	name := testutil.UniqueName("BFE.pool")

	resp := client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "name", name)

	// duplicate -> 555；回读零变更
	resp = client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertErrCode(t, resp, 555)
	resp = client.Get(t, "/open-api/v1/bfe-pools/"+name)
	testutil.AssertSuccess(t, resp)

	// name without BFE. prefix -> 422
	resp = client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name":      testutil.UniqueName("noprefix"),
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertErrCode(t, resp, 422)

	// list returns names
	resp = client.Get(t, "/open-api/v1/bfe-pools")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// get one
	resp = client.Get(t, "/open-api/v1/bfe-pools/"+name)
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "name", name)

	// update (full replace)
	inst := demoInstance()
	inst["weight"] = 50
	resp = client.Patch(t, "/open-api/v1/bfe-pools/"+name, map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{inst},
	})
	testutil.AssertSuccess(t, resp)

	// delete
	resp = client.Delete(t, "/open-api/v1/bfe-pools/"+name)
	testutil.AssertSuccess(t, resp)
}

func TestProductPoolLifecycle(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	name := product + "." + testutil.RandomString(6)

	resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertSuccess(t, resp)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertErrCode(t, resp, 555)

	// prefix mismatch -> 422
	resp = client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name":      "other.pool",
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertErrCode(t, resp, 422)

	// list
	resp = client.Get(t, "/open-api/v1/products/"+product+"/instance-pools")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// get
	resp = client.Get(t, "/open-api/v1/products/"+product+"/instance-pools/"+name)
	testutil.AssertSuccess(t, resp)

	// delete
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/instance-pools/"+name)
	testutil.AssertSuccess(t, resp)
}

func createProduct(t *testing.T, name string) {
	t.Helper()
	resp := client.Post(t, "/open-api/v1/products", map[string]interface{}{
		"name":                name,
		"mail_list":           []string{"op@bfenetwork.com"},
		"phone_list":          []string{"13512341234"},
		"contact_person_list": []string{"manager@bfenetwork.com"},
	})
	testutil.AssertSuccess(t, resp)
}

func TestProductPoolDeleteReferenced(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	pool := createPoolFull(t, product)

	// 子集群引用该实例池
	sub := testutil.UniqueName("sub")
	resp := client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          sub,
		"instance_pool": pool,
	})
	testutil.AssertSuccess(t, resp)

	// 删除被引用的实例池 -> 失败，且回读仍存在
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/instance-pools/"+pool)
	if resp.ErrNum == 200 {
		t.Fatalf("want delete referenced pool fail, got %s", resp)
	}
	resp = client.Get(t, "/open-api/v1/products/"+product+"/instance-pools/"+pool)
	testutil.AssertSuccess(t, resp)
}

func createPoolFull(t *testing.T, product string) string {
	t.Helper()
	name := product + "." + testutil.RandomString(6)
	resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name":      name,
		"instances": []map[string]interface{}{demoInstance()},
	})
	testutil.AssertSuccess(t, resp)
	return name
}
