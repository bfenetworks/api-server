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

package bfe_cluster

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestBFEClusterLifecycle(t *testing.T) {
	name := testutil.UniqueName("bfe-cluster1.sk")
	pool := testutil.UniqueName("BFE.pool1")

	// prepare a BFE pool to be referenced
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

	// create cluster
	resp = client.Post(t, "/open-api/v1/bfe-clusters", map[string]interface{}{
		"name": name,
		"pool": pool,
	})
	testutil.AssertSuccess(t, resp)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/bfe-clusters", map[string]interface{}{
		"name": name,
		"pool": pool,
	})
	testutil.AssertErrCode(t, resp, 555)

	// missing required field -> 422
	resp = client.Post(t, "/open-api/v1/bfe-clusters", map[string]interface{}{"name": name})
	testutil.AssertErrCode(t, resp, 422)

	// list
	resp = client.Get(t, "/open-api/v1/bfe-clusters")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// delete
	resp = client.Delete(t, "/open-api/v1/bfe-clusters/"+name)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/bfe-clusters")
	testutil.AssertListLen(t, resp, 0)
}
