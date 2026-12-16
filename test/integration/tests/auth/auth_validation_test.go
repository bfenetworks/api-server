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

package auth

import (
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

// TestAuthParamValidation 覆盖公共参数类型（UserName/Password/TokenName）的严格校验
func TestAuthParamValidation(t *testing.T) {
	tests := []struct {
		name     string
		body     map[string]interface{}
		wantCode int
	}{
		{
			"用户名含大写和空格",
			map[string]interface{}{"user_name": "Bad Name", "password": "password123", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"用户名为保留名admin",
			map[string]interface{}{"user_name": "admin", "password": "password123", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"用户名为保留名root",
			map[string]interface{}{"user_name": "root", "password": "password123", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"密码过短",
			map[string]interface{}{"user_name": testutil.UniqueName("user"), "password": "1234567", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"密码含空白字符",
			map[string]interface{}{"user_name": testutil.UniqueName("user"), "password": "pass word1", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"密码等于用户名",
			map[string]interface{}{"user_name": "samecred12", "password": "samecred12", "is_admin": false, "type": "normal"},
			422,
		},
		{
			"正常创建（契约边界内）",
			map[string]interface{}{"user_name": testutil.UniqueName("user"), "password": "password123", "is_admin": false, "type": "normal"},
			200,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := client.Post(t, "/open-api/v1/auth/users", tt.body)
			testutil.AssertErrCode(t, resp, tt.wantCode)
		})
	}
}

func TestTokenNameValidation(t *testing.T) {
	for _, tt := range []struct {
		name     string
		token    string
		wantCode int
	}{
		{"保留名default", "default", 422},
		{"保留名system", "system", 422},
		{"非法字符", "bad name", 422},
		{"首尾为点", ".token", 422},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resp := client.Post(t, "/open-api/v1/auth/tokens", map[string]interface{}{
				"name":  tt.token,
				"scope": "System",
			})
			testutil.AssertErrCode(t, resp, tt.wantCode)
		})
	}
}

func TestResetPasswordNewPolicy(t *testing.T) {
	user := testutil.UniqueName("user")
	resp := client.Post(t, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
		"is_admin":  false,
		"type":      "normal",
	})
	testutil.AssertSuccess(t, resp)

	// 新密码过短 -> 422；拒绝后旧密码仍有效
	resp = client.Patch(t, "/open-api/v1/auth/users/"+user+"/passwd", map[string]interface{}{
		"password": "short",
	})
	testutil.AssertErrCode(t, resp, 422)
	resp = client.Post(t, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": user,
		"password":  "password123",
	})
	testutil.AssertSuccess(t, resp)

	// 新密码与用户名为逆序 -> 422
	resp = client.Patch(t, "/open-api/v1/auth/users/"+user+"/passwd", map[string]interface{}{
		"password": reverse(user),
	})
	testutil.AssertErrCode(t, resp, 422)

	// 合法新密码 -> 200
	resp = client.Patch(t, "/open-api/v1/auth/users/"+user+"/passwd", map[string]interface{}{
		"password": "newpassword1",
	})
	testutil.AssertSuccess(t, resp)
}

func reverse(s string) string {
	rs := []rune(s)
	for i, j := 0, len(rs)-1; i < j; i, j = i+1, j-1 {
		rs[i], rs[j] = rs[j], rs[i]
	}
	return string(rs)
}
