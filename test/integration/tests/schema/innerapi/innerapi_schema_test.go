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

package innerapi

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

// allBFEClusters tracks BFE clusters created across tests in this package:
// cluster create requires the scheduler to cover every BFE cluster in the system.
var allBFEClusters []string

// seedResources prepares the minimal config chain so every export is non-trivial.
func seedResources(t *testing.T) (product, bfeCluster string) {
	product = testutil.UniqueName("product")
	bfeCluster = testutil.UniqueName("bfe")
	sub := testutil.UniqueName("sub")
	cluster := testutil.UniqueName("cluster")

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

	pool := product + "." + testutil.RandomString(6)
	resp = client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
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

	resp = client.Post(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          sub,
		"instance_pool": pool,
	})
	testutil.AssertSuccess(t, resp)

	scheduler := map[string]interface{}{}
	for _, one := range allBFEClusters {
		scheduler[one] = map[string]int{sub: 100, "GSLB_BLACKHOLE": 0}
	}

	resp = client.Post(t, "/open-api/v1/products/"+product+"/clusters", map[string]interface{}{
		"name":        cluster,
		"description": "innerapi schema cluster",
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

	// domain + route rule so HostTable/ProductRule are non-empty
	domain := testutil.UniqueName("www") + ".example.com"
	resp = client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": domain,
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Patch(t, "/open-api/v1/products/"+product+"/routes", map[string]interface{}{
		"basic_forward_rules": []map[string]interface{}{
			{
				"host_names":   []string{domain},
				"paths":        []string{"/aaa"},
				"cluster_name": cluster,
				"description":  "",
			},
		},
		"forward_rules": []map[string]interface{}{
			{
				"name":         "default",
				"description":  "",
				"expression":   "default_t()",
				"cluster_name": cluster,
			},
		},
	})
	testutil.AssertSuccess(t, resp)

	// default certificate so server_cert_conf has a Default
	certName := testutil.UniqueName("cert")
	certPEM, keyPEM, err := testutil.GenerateTestCert(certName + ".example.com")
	if err != nil {
		t.Fatalf("generate cert failed: %v", err)
	}
	resp = client.Post(t, "/open-api/v1/certificates", map[string]interface{}{
		"cert_name":         certName,
		"description":       "schema cert",
		"is_default":        true,
		"cert_file_name":    certName + ".crt",
		"cert_file_content": certPEM,
		"key_file_name":     certName + ".key",
		"key_file_content":  keyPEM,
		"expired_date":      "2030-01-01 00:00:00",
	})
	testutil.AssertSuccess(t, resp)

	return product, bfeCluster
}

func TestServerDataConfSchema(t *testing.T) {
	seedResources(t)

	resp := client.Get(t, "/inner-api/v1/configs/tls_conf/server_data_conf")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ServerDataConfSchema)
}

func TestClusterTableSchema(t *testing.T) {
	seedResources(t)

	resp := client.Get(t, "/inner-api/v1/configs/gslb_data/cluster_table")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ClusterTableSchema)
}

func TestGSLBSchema(t *testing.T) {
	seedResources(t)
	// every scheduled cluster must include the queried BFE cluster; only the
	// first seeded BFE cluster is guaranteed to be covered by all clusters
	bfeCluster := allBFEClusters[0]

	resp := client.Get(t, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster="+bfeCluster)
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, GSLBSchema)
}

func TestServerCertConfSchema(t *testing.T) {
	seedResources(t)

	resp := client.Get(t, "/inner-api/v1/configs/protocol/server_cert_conf")
	testutil.AssertSuccess(t, resp)
	testutil.AssertSchema(t, resp, ServerCertConfSchema)

	// 映射断言：证书/私钥路径带 tls_conf_{version}/ 前缀
	var certData map[string]interface{}
	if err := json.Unmarshal(resp.Data, &certData); err != nil {
		t.Fatalf("unmarshal cert conf failed: %v", err)
	}
	version, _ := certData["Version"].(string)
	cfg, _ := certData["Config"].(map[string]interface{})
	certConf, _ := cfg["CertConf"].(map[string]interface{})
	if len(certConf) == 0 {
		t.Fatal("want non-empty CertConf")
	}
	prefix := "tls_conf_" + version + "/"
	for name, item := range certConf {
		one, _ := item.(map[string]interface{})
		if !strings.HasPrefix(one["ServerCertFile"].(string), prefix) ||
			!strings.HasPrefix(one["ServerKeyFile"].(string), prefix) {
			t.Fatalf("cert %s path want prefix %s, got %v", name, prefix, one)
		}
	}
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
