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

package openapi

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestProductSchema(t *testing.T) {
	name := testutil.UniqueName("product")

	resp := client.Post(t, "/open-api/v1/products", map[string]interface{}{
		"name":                name,
		"description":         "schema test",
		"mail_list":           []string{"op@bfenetwork.com"},
		"phone_list":          []string{"13512341234"},
		"contact_person_list": []string{"manager@bfenetwork.com"},
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ProductSchema)

	resp = client.Get(t, "/open-api/v1/products/"+name)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ProductSchema)

	resp = client.Get(t, "/open-api/v1/products")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, ProductSchema)
}

func TestBFEClusterSchema(t *testing.T) {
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

	name := testutil.UniqueName("bfe")
	resp = client.Post(t, "/open-api/v1/bfe-clusters", map[string]interface{}{
		"name": name,
		"pool": pool,
	})
	testutil.AssertSuccess(t, resp)
	allBFEClusters = append(allBFEClusters, name)

	resp = client.Get(t, "/open-api/v1/bfe-clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, BFEClusterSchema)
}

func TestPoolSchemas(t *testing.T) {
	// BFE pool object schema
	name := testutil.UniqueName("BFE.pool")
	resp := client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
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
	testutil.AssertSchema(t, resp, PoolSchema)

	resp = client.Get(t, "/open-api/v1/bfe-pools/"+name)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, PoolSchema)

	// pool list is a string array
	resp = client.Get(t, "/open-api/v1/bfe-pools")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, nil)
}

func TestDomainSchema(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	domain := testutil.UniqueName("www") + ".example.com"

	resp := client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": domain,
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, nil)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains/"+domain+"/use-status")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, DomainUseStatusSchema)
}

func TestSubClusterSchema(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	pool := createProductPool(t, product)
	name := testutil.UniqueName("sub")

	resp := client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          name,
		"instance_pool": pool,
		"description":   "schema test",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, SubClusterSchema)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters/"+name)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, SubClusterSchema)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/sub-clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, SubClusterSchema)
}

func TestClusterSchema(t *testing.T) {
	product, bfeCluster, sub, cluster := setupClusterChain(t)

	body := clusterCreateBody(cluster, bfeCluster, sub)
	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", body)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ClusterSchema)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+cluster)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ClusterSchema)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, ClusterSchema)
}

func TestTrafficSchedulerSchema(t *testing.T) {
	product, _, sub, cluster := setupClusterChain(t)
	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", clusterCreateBody(cluster, allBFEClusters[0], sub))
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/clusters/"+cluster+"/scheduler")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, TrafficSchedulerSchema)
}

func TestRouteRulesSchema(t *testing.T) {
	product, _, sub, cluster := setupClusterChain(t)
	resp := client.Post(t, "/open-api/v1/products/"+product+"/clusters", clusterCreateBody(cluster, allBFEClusters[0], sub))
	testutil.AssertSuccess(t, resp)

	resp = client.Patch(t, "/open-api/v1/products/"+product+"/routes", map[string]interface{}{
		"basic_forward_rules": []map[string]interface{}{
			{
				"host_names":   []string{"a.com"},
				"paths":        []string{"/aaa"},
				"cluster_name": "GO_TO_ADVANCED_RULES",
				"description":  "",
			},
		},
		"forward_rules": []map[string]interface{}{
			{
				"name":         "rule1",
				"description":  "",
				"expression":   `req_host_in("b.com")`,
				"cluster_name": cluster,
			},
			{
				"name":         "default",
				"description":  "",
				"expression":   "default_t()",
				"cluster_name": cluster,
			},
		},
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, RouteRulesSchema)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/routes")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, RouteRulesSchema)
}

func TestCertificateSchema(t *testing.T) {
	name := testutil.UniqueName("cert")
	certPEM, keyPEM, err := testutil.GenerateTestCert(name + ".example.com")
	if err != nil {
		t.Fatalf("generate cert failed: %v", err)
	}

	resp := client.Post(t, "/open-api/v1/certificates", map[string]interface{}{
		"cert_name":         name,
		"description":       "schema cert",
		"is_default":        true,
		"cert_file_name":    name + ".crt",
		"cert_file_content": certPEM,
		"key_file_name":     name + ".key",
		"key_file_content":  keyPEM,
		"expired_date":      "2030-01-01 00:00:00",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, CertificateSchema)

	resp = client.Get(t, "/open-api/v1/certificates")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, CertificateSchema)
}

func TestAuthSchemas(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	user := testutil.UniqueName("user")

	// user
	resp := client.Post(t, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
		"is_admin":  false,
		"type":      "normal",
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/auth/users")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, UserSchema)

	resp = client.Get(t, "/open-api/v1/auth/users/"+user)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, UserDetailSchema)

	// session key
	resp = client.Post(t, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, SessionKeySchema)

	// token
	resp = client.Post(t, "/open-api/v1/auth/tokens", map[string]interface{}{
		"name":         testutil.UniqueName("token"),
		"scope":        "Product",
		"product_name": product,
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, TokenCreatedSchema)

	resp = client.Get(t, "/open-api/v1/auth/tokens")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListSchema(t, resp, TokenSchema)
}

// ---------- helpers ----------

var allBFEClusters []string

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

// setupClusterChain creates product + BFE cluster + pool + sub cluster.
// Cluster creation must cover every BFE cluster in the system, so each call
// registers a new BFE cluster in allBFEClusters.
func setupClusterChain(t *testing.T) (product, bfeCluster, sub, cluster string) {
	product = testutil.UniqueName("product")
	bfeCluster = testutil.UniqueName("bfe")
	sub = testutil.UniqueName("sub")
	cluster = testutil.UniqueName("cluster")

	createProduct(t, product)

	bfepool := testutil.UniqueName("BFE.pool")
	resp := client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name": bfepool,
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
		"name": bfeCluster,
		"pool": bfepool,
	})
	testutil.AssertSuccess(t, resp)
	allBFEClusters = append(allBFEClusters, bfeCluster)

	pool := createProductPool(t, product)
	resp = client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          sub,
		"instance_pool": pool,
	})
	testutil.AssertSuccess(t, resp)
	return
}

// clusterCreateBody builds a full cluster create body whose scheduler covers
// all registered BFE clusters.
func clusterCreateBody(cluster, ownBFE, sub string) map[string]interface{} {
	scheduler := map[string]interface{}{}
	for _, one := range allBFEClusters {
		scheduler[one] = map[string]int{sub: 100, "GSLB_BLACKHOLE": 0}
	}

	return map[string]interface{}{
		"name":        cluster,
		"description": "schema cluster",
		"scheduler":   scheduler,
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
		"sub_clusters": []string{sub},
		"passive_health_check": map[string]interface{}{
			"interval":   1000,
			"failnum":    10,
			"host":       "news.example.com",
			"uri":        "/index.html",
			"statuscode": 200,
		},
	}
}
