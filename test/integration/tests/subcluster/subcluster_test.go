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

	// duplicate -> 555；回读零变更
	resp = client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          name,
		"instance_pool": pool,
	})
	testutil.AssertErrCode(t, resp, 555)
	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters/"+name)
	testutil.AssertDataFieldEquals(t, resp, "description", "desc")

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

func TestSubClusterDeleteMounted(t *testing.T) {
	product := testutil.UniqueName("product")
	bfeCluster := testutil.UniqueName("bfe")
	sub := testutil.UniqueName("sub")
	cluster := testutil.UniqueName("cluster")

	createProduct(t, product)
	createBFECluster(t, product, bfeCluster)
	pool := createProductPool(t, product)

	resp := client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          sub,
		"instance_pool": pool,
	})
	testutil.AssertSuccess(t, resp)

	// 挂载到集群
	resp = client.Post(t, "/open-api/v1/products/"+product+"/clusters", map[string]interface{}{
		"name":        cluster,
		"description": "mount test",
		"scheduler": map[string]interface{}{
			bfeCluster: map[string]int{sub: 100, "GSLB_BLACKHOLE": 0},
		},
		"basic": map[string]interface{}{
			"connection": map[string]interface{}{
				"max_idle_conn_per_rs":   0,
				"cancel_on_client_close": false,
			},
			"retries": map[string]interface{}{
				"max_retry_in_subcluster":    2,
				"max_retry_cross_subcluster": 0,
			},
			"buffers": map[string]interface{}{
				"req_write_buffer_size": 512,
			},
			"timeouts": map[string]interface{}{
				"timeout_conn_serv":         50000,
				"timeout_response_header":   50000,
				"timeout_readbody_client":   30000,
				"timeout_read_client_again": 30000,
				"timeout_write_client":      60000,
			},
		},
		"sticky_sessions": map[string]interface{}{
			"session_sticky_type": "INSTANCE",
			"hash_strategy":       "CLIENT_IP_ONLY",
		},
		"sub_clusters": []string{sub},
		"passive_health_check": map[string]interface{}{
			"interval":   1000,
			"failnum":    10,
			"host":       "news.example.com",
			"uri":        "/index.html",
			"statuscode": 200,
		},
	})
	testutil.AssertSuccess(t, resp)

	// 删除已挂载的子集群 -> 失败，且回读仍存在
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/sub-clusters/"+sub)
	if resp.ErrNum == 200 {
		t.Fatalf("want delete mounted sub cluster fail, got %s", resp)
	}
	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters/"+sub)
	testutil.AssertSuccess(t, resp)
}

func createBFECluster(t *testing.T, product, name string) {
	t.Helper()
	pool := testutil.UniqueName("BFE.pool")
	resp := client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name": pool,
		"instances": []map[string]interface{}{
			{
				"hostname": "hostname1", "ip": "10.70.29.3", "weight": 1,
				"ports": map[string]int{"Default": 80},
				"tags":  map[string]string{"tag1": "val1"},
			},
		},
	})
	testutil.AssertSuccess(t, resp)
	resp = client.Post(t, "/open-api/v1/bfe-clusters", map[string]interface{}{
		"name": name,
		"pool": pool,
	})
	testutil.AssertSuccess(t, resp)
}
