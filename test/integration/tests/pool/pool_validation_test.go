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

package pool

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

// TestPoolParamValidation 覆盖 ProductName/PoolName/Hostname/端口范围等严格校验
func TestPoolParamValidation(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)

	// 产品线名非法（含大写 / 含点 / 首尾为-） -> 422
	for _, name := range []string{"BadProduct", "bad.product", "-bad"} {
		resp := client.Post(t, "/open-api/v1/products", map[string]interface{}{
			"name":      name,
			"mail_list": []string{"op@bfenetwork.com"},
		})
		testutil.AssertErrCode(t, resp, 422)
	}

	legalInstance := func() map[string]interface{} {
		return map[string]interface{}{
			"hostname": "hostname1",
			"ip":       "10.70.29.3",
			"weight":   1,
			"ports":    map[string]int{"Default": 80},
			"tags":     map[string]string{"tag1": "val1"},
		}
	}

	t.Run("实例池名片段含大写", func(t *testing.T) {
		resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
			"name":      product + ".BadPool",
			"instances": []map[string]interface{}{legalInstance()},
		})
		testutil.AssertErrCode(t, resp, 422)
	})

	t.Run("实例池名片段首尾为连字符", func(t *testing.T) {
		resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
			"name":      product + ".-bad",
			"instances": []map[string]interface{}{legalInstance()},
		})
		testutil.AssertErrCode(t, resp, 422)
	})

	t.Run("主机名单字符标签", func(t *testing.T) {
		inst := legalInstance()
		inst["hostname"] = "h"
		resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
			"name":      product + "." + testutil.RandomString(6),
			"instances": []map[string]interface{}{inst},
		})
		testutil.AssertErrCode(t, resp, 422)
	})

	t.Run("端口越界", func(t *testing.T) {
		inst := legalInstance()
		inst["ports"] = map[string]int{"Default": 65536}
		resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
			"name":      product + "." + testutil.RandomString(6),
			"instances": []map[string]interface{}{inst},
		})
		testutil.AssertErrCode(t, resp, 422)
	})

	t.Run("端口名含空白", func(t *testing.T) {
		inst := legalInstance()
		inst["ports"] = map[string]int{"bad port": 80}
		resp := client.Post(t, "/open-api/v1/products/"+product+"/instance-pools", map[string]interface{}{
			"name":      product + "." + testutil.RandomString(6),
			"instances": []map[string]interface{}{inst},
		})
		testutil.AssertErrCode(t, resp, 422)
	})

	t.Run("BFE池名片段非法", func(t *testing.T) {
		resp := client.Post(t, "/open-api/v1/bfe-pools", map[string]interface{}{
			"name":      "BFE.BadPool",
			"instances": []map[string]interface{}{legalInstance()},
		})
		testutil.AssertErrCode(t, resp, 422)
	})
}
