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

package subcluster

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestSubClusterLifecycle(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	pool := createProductPool(t, product)
	name := testutil.UniqueName("sub")

	resp := client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          name,
		"instance_pool": pool,
		"description":   "desc",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "name", name)
	testutil.AssertDataFieldEquals(t, resp, "instance_pool", pool)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          name,
		"instance_pool": pool,
	})
	testutil.AssertErrCode(t, resp, 555)

	// pool not exist -> 422
	resp = client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          testutil.UniqueName("sub"),
		"instance_pool": product + ".nothing",
	})
	testutil.AssertErrCode(t, resp, 422)

	// list
	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// get one
	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters/"+name)
	testutil.AssertSuccess(t, resp)

	// update description (name must be carried per current validation)
	resp = client.Patch(t, "/open-api/v1/products/"+product+"/sub-clusters/"+name, map[string]interface{}{
		"name":        name,
		"description": "desc2",
	})
	testutil.AssertSuccess(t, resp)

	// delete (not mounted)
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/sub-clusters/"+name)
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

func createProductPool(t *testing.T, product string) string {
	t.Helper()
	name := product + "." + testutil.RandomString(6)
	resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name": name,
		"instances": []map[string]interface{}{
			{
				"hostname": "hostname1", "ip": "10.70.29.3", "weight": 1,
				"ports": map[string]int{"Default": 80},
				"tags":  map[string]string{"tag1": "val1"},
			},
		},
	})
	testutil.AssertSuccess(t, resp)
	return name
}
