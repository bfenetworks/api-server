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

package domain

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestDomainLifecycle(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)
	domain := testutil.UniqueName("www") + ".example.com"

	resp := client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": domain,
	})
	testutil.AssertSuccess(t, resp)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": domain,
	})
	testutil.AssertErrCode(t, resp, 555)

	// list
	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// use status: not used
	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains/"+domain+"/use-status")
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "be_used", false)

	// delete
	resp = client.Delete(t, "/open-api/v1/products/"+product+"/domains/"+domain)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains")
	testutil.AssertListLen(t, resp, 0)
}

func TestDomainWildcardCover(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)

	// wildcard domain
	wildcard := "*." + testutil.UniqueName("wc") + ".example.com"
	resp := client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": wildcard,
	})
	testutil.AssertSuccess(t, resp)

	// covered host -> model error；回读零变更
	covered := "x." + wildcard[2:]
	resp = client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": covered,
	})
	if resp.ErrNum == 200 {
		t.Fatalf("want wildcard cover rejection, got %s", resp)
	}
	resp = client.Get(t, "/open-api/v1/products/"+product+"/domains")
	testutil.AssertListLen(t, resp, 1)

	// deeper level not covered -> ok
	deeper := "a.b." + wildcard[2:]
	resp = client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
		"name": deeper,
	})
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

func TestDomainNameValidation(t *testing.T) {
	product := testutil.UniqueName("product")
	createProduct(t, product)

	for _, tt := range []struct {
		name     string
		domain   string
		wantCode int
	}{
		{"非法标签-首字符为连字符", "-bad.example.com", 422},
		{"非法标签-尾字符为连字符", "bad-.example.com", 422},
		{"空标签", "bad..example.com", 422},
		{"二级通配非法", "*.*.example.com", 422},
		{"正常域名", testutil.UniqueName("www") + ".example.com", 200},
		{"正常泛域名", "*." + testutil.UniqueName("wc") + ".example.com", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resp := client.Post(t, "/open-api/v1/products/"+product+"/domains", map[string]interface{}{
				"name": tt.domain,
			})
			testutil.AssertErrCode(t, resp, tt.wantCode)
		})
	}
}
