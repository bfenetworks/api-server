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

package route

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func routeBody(clusterName string) map[string]interface{} {
	return map[string]interface{}{
		"basic_forward_rules": []map[string]interface{}{
			{
				"host_names":   []string{"a.com"},
				"paths":        []string{"/aaa"},
				"cluster_name": "GO_TO_ADVANCED_RULES",
			},
		},
		"forward_rules": []map[string]interface{}{
			{
				"name":         "rule1",
				"expression":   `req_host_in("b.com")`,
				"cluster_name": clusterName,
			},
			{
				"name":         "default",
				"expression":   "default_t()",
				"cluster_name": clusterName,
			},
		},
	}
}

func TestRouteUpsertAndList(t *testing.T) {
	product, cluster := setupProductWithCluster(t)

	resp := client.Patch(t, "/open-api/v1/products/"+product+"/routes", routeBody(cluster))
	testutil.AssertSuccess(t, resp)

	// list back
	resp = client.Get(t, "/open-api/v1/products/"+product+"/routes")
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldNotEmpty(t, resp, "forward_rules")

	// upsert with not exist cluster -> 500
	resp = client.Patch(t, "/open-api/v1/products/"+product+"/routes", routeBody("no-such-cluster"))
	if resp.ErrNum != 500 {
		t.Fatalf("want ErrNum 500, got %s", resp)
	}
}

func TestExpressionVerify(t *testing.T) {
	resp := client.Patch(t, "/open-api/v1/expression/verify", map[string]interface{}{
		"expression": `default_t()`,
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Patch(t, "/open-api/v1/expression/verify", map[string]interface{}{
		"expression": `req_host_in(`,
	})
	// invalid expression returns failure (500) with VerifyResult detail
	if resp.ErrNum == 200 {
		t.Fatalf("want failure for invalid expression, got %s", resp)
	}
}

func setupProductWithCluster(t *testing.T) (string, string) {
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
		"description": "route test cluster",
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
	return product, cluster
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
