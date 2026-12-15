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

package auth

import (
	"encoding/json"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

func TestUserSessionAndTokenLifecycle(t *testing.T) {
	user := testutil.UniqueName("user")
	product := testutil.UniqueName("product")

	// create user
	resp := client.Post(t, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
		"is_admin":  false,
		"type":      "normal",
	})
	testutil.AssertSuccess(t, resp)

	// duplicate user -> 500 (model error "User Existed")
	resp = client.Post(t, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
		"is_admin":  false,
		"type":      "normal",
	})
	if resp.ErrNum != 500 {
		t.Fatalf("want ErrNum 500 for duplicate user, got %s", resp)
	}

	// login -> session key
	resp = client.Post(t, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldEquals(t, resp, "user_name", user)
	testutil.AssertDataFieldNotEmpty(t, resp, "session_key")

	var sessionData map[string]interface{}
	if err := json.Unmarshal(resp.Data, &sessionData); err != nil {
		t.Fatalf("unmarshal session data failed: %v", err)
	}
	sessionKey, _ := sessionData["session_key"].(string)

	// wrong password -> 401
	resp = client.Post(t, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": user,
		"password":  "wrong",
	})
	testutil.AssertErrCode(t, resp, 401)

	// destroy session key
	resp = client.Delete(t, "/open-api/v1/auth/session-keys/"+sessionKey)
	testutil.AssertSuccess(t, resp)

	// reset password
	resp = client.Patch(t, "/open-api/v1/auth/users/"+user+"/passwd", map[string]interface{}{
		"password": "newpassword1",
	})
	testutil.AssertSuccess(t, resp)

	// set admin
	resp = client.Patch(t, "/open-api/v1/auth/users/"+user+"/is_admin", map[string]interface{}{
		"is_admin": true,
	})
	testutil.AssertSuccess(t, resp)

	// create product for token binding
	resp = client.Post(t, "/open-api/v1/products", map[string]interface{}{
		"name":                product,
		"mail_list":           []string{"op@bfenetwork.com"},
		"phone_list":          []string{"13512341234"},
		"contact_person_list": []string{"manager@bfenetwork.com"},
	})
	testutil.AssertSuccess(t, resp)

	// create token bound to product
	tokenName := testutil.UniqueName("token")
	resp = client.Post(t, "/open-api/v1/auth/tokens", map[string]interface{}{
		"name":         tokenName,
		"scope":        "Product",
		"product_name": product,
	})
	testutil.AssertSuccess(t, resp)
	testutil.AssertDataFieldNotEmpty(t, resp, "token")

	// token list
	resp = client.Get(t, "/open-api/v1/auth/tokens")
	testutil.AssertSuccess(t, resp)
	testutil.AssertListLen(t, resp, 1)

	// user-product authorization
	resp = client.Post(t, "/open-api/v1/auth/users/"+user+"/products/"+product, nil)
	testutil.AssertSuccess(t, resp)

	resp = client.Get(t, "/open-api/v1/auth/users/actions/search-by-product/"+product)
	testutil.AssertSuccess(t, resp)

	resp = client.Delete(t, "/open-api/v1/auth/users/"+user+"/products/"+product)
	testutil.AssertSuccess(t, resp)

	// delete token / user
	resp = client.Delete(t, "/open-api/v1/auth/tokens/"+tokenName)
	testutil.AssertSuccess(t, resp)

	resp = client.Delete(t, "/open-api/v1/auth/users/"+user)
	testutil.AssertSuccess(t, resp)
}

func TestTokenCreateScopeProductRequiresProduct(t *testing.T) {
	resp := client.Post(t, "/open-api/v1/auth/tokens", map[string]interface{}{
		"name":  testutil.UniqueName("token"),
		"scope": "Product",
	})
	testutil.AssertErrCode(t, resp, 422)
}
