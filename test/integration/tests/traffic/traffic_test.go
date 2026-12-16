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

package traffic

import (
	"encoding/json"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

// setupCluster creates the full dependency chain and returns product, bfeCluster, cluster, subCluster names.
func setupCluster(t *testing.T) (string, string, string, string) {
	product := testutil.UniqueName("product")
	bfeCluster := testutil.UniqueName("bfe")
	sub := testutil.UniqueName("sub")
	cluster := testutil.UniqueName("cluster")

	createProduct(t, product)
	createBFECluster(t, bfeCluster)
	pool := createProductPool(t, product)
	createSubCluster(t, product, pool, sub)

	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", map[string]interface{}{
		"name":        cluster,
		"description": "traffic test cluster",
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
	return product, bfeCluster, cluster, sub
}

func TestTrafficSchedulerGetAndUpdate(t *testing.T) {
	product, bfeCluster, cluster, sub := setupCluster(t)

	// default scheduler: new sub cluster gets weight 0
	resp := client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+cluster+"/scheduler")
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "cluster", cluster)

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal scheduler failed: %v", err)
	}
	scheduler, _ := data["scheduler"].(map[string]interface{})
	matrix, _ := scheduler[bfeCluster].(map[string]interface{})
	if matrix == nil {
		t.Fatalf("want scheduler matrix for %s, got %v", bfeCluster, scheduler)
	}

	// set weights (must sum to 100)
	resp = client.Patch(t, "/open-api/v1/products/"+product+"/clusters/"+cluster+"/scheduler", map[string]interface{}{
		bfeCluster: map[string]int{sub: 100, "GSLB_BLACKHOLE": 0},
	})
	testutil.AssertSuccess(t, resp)

	// read back
	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+cluster+"/scheduler")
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

func createBFECluster(t *testing.T, name string) {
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

func createSubCluster(t *testing.T, product, pool, name string) {
	t.Helper()
	resp := client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          name,
		"instance_pool": pool,
	})
	testutil.AssertSuccess(t, resp)
}
