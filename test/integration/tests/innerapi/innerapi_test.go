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
	"bytes"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestServerDataConfExport(t *testing.T) {
	_, cluster := seedClusterChain(t)

	// 导出仅覆盖拥有域名的产品线：先注册域名，再追加 GO_TO_ADVANCED_RULES 基础规则
	product := productOfCluster(cluster)
	domain := testutil.UniqueName("adv") + ".example.com"
	resp := client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": domain,
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Patch(t, "/open-api/v1/products/"+product+"/routes", map[string]interface{}{
		"basic_forward_rules": []map[string]interface{}{
			{
				"host_names":   []string{domain},
				"paths":        []string{"/x"},
				"cluster_name": "GO_TO_ADVANCED_RULES",
			},
		},
		"forward_rules": []map[string]interface{}{
			{
				"name":         "default",
				"expression":   "default_t()",
				"cluster_name": cluster,
			},
		},
	})
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/inner-api/v1/configs/tls_conf/server_data_conf")
	testutil.AssertSuccess(t, resp)

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal server_data_conf failed: %v", err)
	}
	for _, key := range []string{"Version", "HostTable", "RouteTable", "ClusterConf"} {
		if _, ok := data[key]; !ok {
			t.Fatalf("want %s in export data, got keys %v", key, data)
		}
	}

	// 映射断言：GO_TO_ADVANCED_RULES 导出为 ADVANCED_MODE；保留集群不导出集群配置
	routeTable, _ := data["RouteTable"].(map[string]interface{})
	basicRule, _ := routeTable["BasicRule"].(map[string]interface{})
	foundAdvanced := false
	for _, rules := range basicRule {
		for _, item := range rules.([]interface{}) {
			rule, _ := item.(map[string]interface{})
			if rule["ClusterName"] == "ADVANCED_MODE" {
				foundAdvanced = true
			}
		}
	}
	if !foundAdvanced {
		t.Fatalf("want GO_TO_ADVANCED_RULES exported as ADVANCED_MODE, got %v", routeTable)
	}
	clusterConf, _ := data["ClusterConf"].(map[string]interface{})
	conf, _ := clusterConf["Config"].(map[string]interface{})
	if _, ok := conf[cluster]; !ok {
		t.Fatalf("want cluster %s in ClusterConf.Config, got %v", cluster, conf)
	}
	if _, ok := conf["GSLB_BLACKHOLE"]; ok {
		t.Fatal("GSLB_BLACKHOLE must not be exported in ClusterConf")
	}
	if _, ok := conf["ADVANCED_MODE"]; ok {
		t.Fatal("ADVANCED_MODE must not be exported in ClusterConf")
	}
}

func TestClusterTableExportAndIncrementalSync(t *testing.T) {
	seedClusterChain(t)

	// invalid version format -> 422
	resp := client.Get(t, "/inner-api/v1/configs/gslb_data/cluster_table?version=abc")
	testutil.AssertErrCode(t, resp, 422)

	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/cluster_table")
	testutil.AssertSuccess(t, resp)

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal cluster table failed: %v", err)
	}
	version, _ := data["Version"].(string)
	if version == "" {
		t.Fatalf("want version in export data, got %v", data)
	}

	// unchanged config -> no Data on incremental pull
	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/cluster_table?version="+version)
	testutil.AssertSuccess(t, resp)
	if len(resp.Data) != 0 && string(resp.Data) != "null" {
		t.Fatalf("want empty Data for unchanged config, got %s", resp.Data)
	}

	// 结构与保留名断言：后端实例字段完整；GSLB_BLACKHOLE 不导出后端
	config, _ := data["Config"].(map[string]interface{})
	if _, ok := config["GSLB_BLACKHOLE"]; ok {
		t.Fatal("GSLB_BLACKHOLE must not be exported in cluster_table")
	}
	for cname, subMap := range config {
		for sname, backends := range subMap.(map[string]interface{}) {
			for _, b := range backends.([]interface{}) {
				backend, _ := b.(map[string]interface{})
				for _, field := range []string{"Name", "Addr", "Port", "Weight"} {
					if _, ok := backend[field]; !ok {
						t.Fatalf("backend field %s missing in %s/%s: %v", field, cname, sname, backend)
					}
				}
			}
		}
	}
}

func TestGSLBExport(t *testing.T) {
	seedClusterChain(t)
	// every scheduled cluster must include the queried BFE cluster; only the
	// first seeded BFE cluster is guaranteed to be covered by all clusters
	bfeCluster := allBFEClusters[0]

	// missing bfe_cluster -> 422
	resp := client.Get(t, "/inner-api/v1/configs/gslb_data/gslb")
	testutil.AssertErrCode(t, resp, 422)

	// illegal bfe_cluster charset -> 422
	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster=bad%20name")
	testutil.AssertErrCode(t, resp, 422)

	// invalid version format -> 422
	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster="+bfeCluster+"&version=2021")
	testutil.AssertErrCode(t, resp, 422)

	resp = client.Get(t, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster="+bfeCluster)
	testutil.AssertSuccess(t, resp)

	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal gslb failed: %v", err)
	}
	if data["Hostname"] != "gslb.manual.com" {
		t.Fatalf("want gslb.manual.com, got %v", data["Hostname"])
	}
	clusters, _ := data["Clusters"].(map[string]interface{})
	if len(clusters) == 0 {
		t.Fatalf("want non-empty Clusters, got %v", data)
	}
}

func TestExtraFilesExport(t *testing.T) {
	// seed an extra file directly in the database
	db, err := sm.OpenDB()
	if err != nil {
		t.Fatalf("open db failed: %v", err)
	}
	defer db.Close()
	content := "module content " + testutil.RandomString(6)
	if _, err := db.Exec(
		"INSERT INTO extra_files (name, product_id, description, md5, content, created_at) VALUES (?, 0, 'it', 'md5', ?, ?)",
		"module.data", content, time.Now()); err != nil {
		t.Fatalf("seed extra file failed: %v", err)
	}

	// raw bytes export
	status, contentType, body := client.GetRaw(t, "/inner-api/v1/configs/extra_files/module.data")
	if status != 200 {
		t.Fatalf("want 200, got %d", status)
	}
	if contentType != "application/octet-stream" {
		t.Fatalf("want application/octet-stream, got %s", contentType)
	}
	if !bytes.Equal(body, []byte(content)) {
		t.Fatalf("want raw content, got %s", body)
	}

	// file name with backslash -> 422
	status, _, _ = client.GetRaw(t, "/inner-api/v1/configs/extra_files/a%5cb")
	if status != 422 {
		t.Fatalf("want 422 for file name with backslash, got %d", status)
	}

	// missing file -> 404
	resp := client.Get(t, "/inner-api/v1/configs/extra_files/nothing.data")
	testutil.AssertErrCode(t, resp, 404)
}

// productOfCluster 由集群名反推产品线名（两者均为 UniqueName 生成，集群创建时记录）
func productOfCluster(cluster string) string {
	if v, ok := clusterProducts[cluster]; ok {
		return v
	}
	panic("unknown cluster " + cluster)
}

var clusterProducts = map[string]string{}

// allBFEClusters tracks BFE clusters created across tests in this package:
// cluster create requires the scheduler to cover every BFE cluster in the system.
var allBFEClusters []string

// seedClusterChain creates product/bfe cluster/pool/sub cluster/cluster via the
// OpenAPI and returns the BFE cluster name.
func seedClusterChain(t *testing.T) (string, string) {
	product := testutil.UniqueName("product")
	bfeCluster := testutil.UniqueName("bfe")
	sub := testutil.UniqueName("sub")
	cluster := testutil.UniqueName("cluster")

	postOK(t, "/open-api/v1/products", map[string]interface{}{
		"name":                product,
		"mail_list":           []string{"op@bfenetwork.com"},
		"phone_list":          []string{"13512341234"},
		"contact_person_list": []string{"manager@bfenetwork.com"},
	})

	pool := testutil.UniqueName("BFE.pool")
	postOK(t, "/open-api/v1/bfe-pools", map[string]interface{}{
		"name": pool,
		"instances": []map[string]interface{}{
			{
				"hostname": "hostname1", "ip": "10.70.29.3", "weight": 1,
				"ports": map[string]int{"Default": 80},
				"tags":  map[string]string{"tag1": "val1"},
			},
		},
	})
	postOK(t, "/open-api/v1/bfe-clusters", map[string]interface{}{
		"name": bfeCluster,
		"pool": pool,
	})
	allBFEClusters = append(allBFEClusters, bfeCluster)

	ppool := product + "." + testutil.RandomString(6)
	postOK(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
		"name": ppool,
		"instances": []map[string]interface{}{
			{
				"hostname": "hostname1", "ip": "10.70.29.3", "weight": 1,
				"ports": map[string]int{"Default": 80},
				"tags":  map[string]string{"tag1": "val1"},
			},
		},
	})
	postOK(t, "/open-api/v1/products/"+product+"/sub-clusters", map[string]interface{}{
		"name":          sub,
		"instance_pool": ppool,
	})

	// scheduler must cover every BFE cluster in the system
	scheduler := map[string]interface{}{}
	for _, one := range allBFEClusters {
		scheduler[one] = map[string]int{sub: 100, "GSLB_BLACKHOLE": 0}
	}

	postOK(t, "/open-api/v1/products/"+product+"/clusters", map[string]interface{}{
		"name":        cluster,
		"description": "innerapi test cluster",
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

	// upsert route rules so the export has a ProductRule
	client.Patch(t, "/open-api/v1/products/"+product+"/routes", map[string]interface{}{
		"forward_rules": []map[string]interface{}{
			{
				"name":         "default",
				"expression":   "default_t()",
				"cluster_name": cluster,
			},
		},
	})
	clusterProducts[cluster] = product
	return bfeCluster, cluster
}

func postOK(t *testing.T, path string, body interface{}) {
	t.Helper()
	resp := client.Post(t, path, body)
	testutil.AssertSuccess(t, resp)
}

var _ = sql.ErrNoRows // keep sql import when assertions change
