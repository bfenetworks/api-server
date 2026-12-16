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

package cluster

import (
	"strings"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func clusterCreateBody(name string, bfeCluster string, subClusters []string) map[string]interface{} {
	lbMatrix := map[string]interface{}{"GSLB_BLACKHOLE": 0}
	if len(subClusters) > 0 {
		lbMatrix[subClusters[0]] = 100
	}
	return map[string]interface{}{
		"name":        name,
		"description": "cluster desc",
		"scheduler": map[string]interface{}{
			bfeCluster: lbMatrix,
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
			"hash_strategy":       "CLIENT_ID_ONLY",
			"hash_header":         "Cookie:USERID",
		},
		"sub_clusters": subClusters,
		"passive_health_check": map[string]interface{}{
			"interval":   1000,
			"failnum":    10,
			"host":       "news.example.com",
			"uri":        "/index.html",
			"statuscode": 200,
		},
	}
}

func TestClusterLifecycle(t *testing.T) {
	product, bfeCluster, sub1, sub2 := testutil.UniqueName("product"), testutil.UniqueName("bfe"), testutil.UniqueName("sub"), testutil.UniqueName("sub")
	createProduct(t, product)
	createBFECluster(t, bfeCluster)
	pool := createProductPool(t, product)
	createSubCluster(t, product, pool, sub1)
	createSubCluster(t, product, pool, sub2)

	name := testutil.UniqueName("cluster")
	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", clusterCreateBody(name, bfeCluster, []string{sub1}))
	testutil.AssertSuccess(t, resp)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/products/"+product+"/clusters", clusterCreateBody(name, bfeCluster, []string{sub1}))
	testutil.AssertErrCode(t, resp, 555)

	// sub cluster already mounted -> model error；回读零变更
	resp = client.Post(t, "/open-api/v1/products/"+product+"/clusters", clusterCreateBody(testutil.UniqueName("cluster"), bfeCluster, []string{sub1}))
	if resp.ErrNum != 500 {
		t.Fatalf("want ErrNum 500 for mounted sub cluster, got %s", resp)
	}
	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters")
	testutil.AssertListLen(t, resp, 1)

	// list
	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// get one
	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+name)
	testutil.AssertSuccess(t, resp)

	// ready state
	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+name+"/ready")
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "ready", true)

	// update basic: change description
	body := clusterCreateBody(name, bfeCluster, nil)
	delete(body, "sub_clusters")
	delete(body, "scheduler")
	resp = client.Patch(t, "/open-api/v1/products/"+product+"/clusters/"+name, map[string]interface{}{
		"description": "updated desc",
		"basic":       body["basic"],
	})
	testutil.AssertSuccess(t, resp)

	// update sub clusters: mount sub2 additionally
	resp = client.Patch(t, "/open-api/v1/products/"+product+"/clusters/"+name+"/sub-clusters", map[string]interface{}{
		"sub_clusters": []string{sub1, sub2},
	})
	testutil.AssertSuccess(t, resp)

	// delete
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/clusters/"+name)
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

func TestClusterRejectedConfigNotLeaked(t *testing.T) {
	product := testutil.UniqueName("product")
	bfeCluster := testutil.UniqueName("bfe")
	sub := testutil.UniqueName("sub")

	createProduct(t, product)
	createBFECluster(t, bfeCluster)
	pool := createProductPool(t, product)
	createSubCluster(t, product, pool, sub)

	// 权重和不为100 -> 422
	badCluster := testutil.UniqueName("cluster")
	body := clusterCreateBody(badCluster, bfeCluster, []string{sub})
	body["scheduler"] = map[string]interface{}{
		bfeCluster: map[string]int{"GSLB_BLACKHOLE": 0},
	}
	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", body)
	testutil.AssertErrCode(t, resp, 422)

	// 防泄漏：被拒绝的集群不得出现在 gslb 导出中
	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster="+bfeCluster)
	testutil.AssertSuccess(t, resp)
	raw := string(resp.Data)
	if strings.Contains(raw, badCluster) {
		t.Fatalf("rejected cluster %s leaked into gslb export: %s", badCluster, raw)
	}
}
