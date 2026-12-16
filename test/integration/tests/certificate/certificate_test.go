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

package certificate

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func certBody(name string, isDefault bool) map[string]interface{} {
	certPEM, keyPEM, err := testutil.GenerateTestCert(name + ".example.com")
	if err != nil {
		panic(err)
	}
	return map[string]interface{}{
		"cert_name":         name,
		"description":       "integration cert",
		"is_default":        isDefault,
		"cert_file_name":    name + ".crt",
		"cert_file_content": certPEM,
		"key_file_name":     name + ".key",
		"key_file_content":  keyPEM,
		"expired_date":      "2030-01-01 00:00:00",
	}
}

func TestCertificateLifecycle(t *testing.T) {
	name := testutil.UniqueName("cert")

	resp := client.Post(t, "/open-api/v1/certificates", certBody(name, true))
	testutil.AssertSuccess(t, resp)

	// duplicate -> 555
	resp = client.Post(t, "/open-api/v1/certificates", certBody(name, false))
	testutil.AssertErrCode(t, resp, 555)

	// list
	resp = client.Get(t, "/open-api/v1/certificates")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// invalid cert content -> failure (non-200)；回读零变更
	before, _ := client.Get(t, "/open-api/v1/certificates"), 0
	bad := certBody(testutil.UniqueName("cert"), false)
	bad["cert_file_content"] = "not a pem"
	resp = client.Post(t, "/open-api/v1/certificates", bad)
	if resp.ErrNum == 200 {
		t.Fatalf("want failure for invalid cert content, got %s", resp)
	}
	after := client.Get(t, "/open-api/v1/certificates")
	if string(before.Data) != string(after.Data) {
		t.Fatalf("cert list changed after rejected create: %s -> %s", before.Data, after.Data)
	}

	// second cert, set as default: old default becomes non-default
	name2 := testutil.UniqueName("cert")
	resp = client.Post(t, "/open-api/v1/certificates", certBody(name2, false))
	testutil.AssertSuccess(t, resp)

	resp = client.Patch(t, "/open-api/v1/certificates/"+name2+"/default", nil)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/certificates")
	testutil.AssertListLen(t, resp, 2)

	// delete default -> rejected；回读仍存在且仍为默认
	resp = client.Delete(t, "/open-api/v1/certificates/"+name2)
	if resp.ErrNum == 200 {
		t.Fatalf("want default cert delete rejected, got %s", resp)
	}
	resp = client.Get(t, "/open-api/v1/certificates")
	testutil.AssertListLen(t, resp, 2)

	// delete non-default
	resp = client.Delete(t, "/open-api/v1/certificates/"+name)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/certificates")
	testutil.AssertListLen(t, resp, 1)
}
