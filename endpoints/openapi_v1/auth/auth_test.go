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

package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"github.com/bfenetworks/api-server/endpoints/middleware"
	"github.com/bfenetworks/api-server/endpoints/openapi_v1"
	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/stateful"
	"github.com/bfenetworks/api-server/stateful/container"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }

func contains(list []string, s string) bool {
	for _, one := range list {
		if one == s {
			return true
		}
	}
	return false
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type fakeAuthenticateStorager struct {
	users  map[int64]*iauth.User
	tokens map[int64]*iauth.Token
	nextID int64
}

func newFakeAuthenticateStorager() *fakeAuthenticateStorager {
	return &fakeAuthenticateStorager{
		users:  map[int64]*iauth.User{},
		tokens: map[int64]*iauth.Token{},
		nextID: 100,
	}
}

func (f *fakeAuthenticateStorager) FetchUser(ctx context.Context, param *iauth.UserFilter) (*iauth.User, error) {
	for _, one := range f.users {
		if param.Name != nil && *param.Name != one.Name {
			continue
		}
		if param.Type != nil && *param.Type != one.Type {
			continue
		}
		if param.SessionKey != nil && *param.SessionKey != one.SessionKey {
			continue
		}
		return one, nil
	}
	return nil, nil
}

func (f *fakeAuthenticateStorager) FetchUserList(ctx context.Context, param *iauth.UserFilter) ([]*iauth.User, error) {
	rst := []*iauth.User{}
	for _, one := range f.users {
		if param != nil && param.Type != nil && *param.Type != one.Type {
			continue
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeAuthenticateStorager) CreateUser(ctx context.Context, param *iauth.UserParam) error {
	f.nextID++
	f.users[f.nextID] = &iauth.User{
		ID:                 f.nextID,
		Name:               *param.Name,
		Type:               iauth.UserTypeNormal,
		Password:           derefStr(param.Password),
		Admin:              contains(param.Scopes, iauth.ScopeSystem),
		SessionKeyCreateAt: time.Now(),
	}
	return nil
}

func (f *fakeAuthenticateStorager) UpdateUser(ctx context.Context, user *iauth.User, param *iauth.UserParam) error {
	one, ok := f.users[user.ID]
	if !ok {
		return xerror.WrapRecordNotExist("User")
	}
	if param.Password != nil {
		one.Password = *param.Password
	}
	if param.SessionKey != nil {
		one.SessionKey = *param.SessionKey
	}
	if param.SessionKeyCreateAt != nil {
		one.SessionKeyCreateAt = *param.SessionKeyCreateAt
	}
	return nil
}

func (f *fakeAuthenticateStorager) DeleteUser(ctx context.Context, user *iauth.User) error {
	delete(f.users, user.ID)
	return nil
}

func (f *fakeAuthenticateStorager) FetchTokens(ctx context.Context, param *iauth.TokenFilter) ([]*iauth.Token, error) {
	rst := []*iauth.Token{}
	for _, one := range f.tokens {
		if param != nil {
			if param.Name != nil && *param.Name != one.Name {
				continue
			}
			if param.Token != nil && *param.Token != one.Token {
				continue
			}
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeAuthenticateStorager) CreateToken(ctx context.Context, param *iauth.TokenParam) error {
	f.nextID++
	f.tokens[f.nextID] = &iauth.Token{
		ID:    f.nextID,
		Name:  *param.Name,
		Token: derefStr(param.Token),
		Scope: derefStr(param.Scope),
	}
	return nil
}

func (f *fakeAuthenticateStorager) DeleteToken(ctx context.Context, param *iauth.Token) error {
	delete(f.tokens, param.ID)
	return nil
}

type fakeAuthorizeStorager struct {
	userProducts  map[int64][]int64
	tokenProducts map[int64][]int64
}

func newFakeAuthorizeStorager() *fakeAuthorizeStorager {
	return &fakeAuthorizeStorager{
		userProducts:  map[int64][]int64{},
		tokenProducts: map[int64][]int64{},
	}
}

func (f *fakeAuthorizeStorager) UnbindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	kept := []int64{}
	for _, pid := range f.userProducts[user.ID] {
		if pid != product.ID {
			kept = append(kept, pid)
		}
	}
	f.userProducts[user.ID] = kept
	return nil
}
func (f *fakeAuthorizeStorager) UnbindUserAllProduct(ctx context.Context, user *iauth.User) error {
	delete(f.userProducts, user.ID)
	return nil
}
func (f *fakeAuthorizeStorager) BindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	f.userProducts[user.ID] = append(f.userProducts[user.ID], product.ID)
	return nil
}
func (f *fakeAuthorizeStorager) FetchUserProducts(ctx context.Context, user *iauth.User) ([]*ibasic.Product, error) {
	rst := []*ibasic.Product{}
	for _, pid := range f.userProducts[user.ID] {
		rst = append(rst, &ibasic.Product{ID: pid})
	}
	return rst, nil
}
func (f *fakeAuthorizeStorager) FetchProductUsers(ctx context.Context, product *ibasic.Product) ([]*iauth.User, error) {
	return nil, nil
}
func (f *fakeAuthorizeStorager) UpdateUserScopes(ctx context.Context, user *iauth.User, scopes []string) error {
	return nil
}
func (f *fakeAuthorizeStorager) IsUserProductGranted(ctx context.Context, user *iauth.User, product *ibasic.Product) (bool, error) {
	for _, pid := range f.userProducts[user.ID] {
		if pid == product.ID {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeAuthorizeStorager) UnbindTokenAllProduct(ctx context.Context, token *iauth.Token) error {
	delete(f.tokenProducts, token.ID)
	return nil
}
func (f *fakeAuthorizeStorager) BindTokenProduct(ctx context.Context, token *iauth.Token, product *ibasic.Product) error {
	f.tokenProducts[token.ID] = append(f.tokenProducts[token.ID], product.ID)
	return nil
}
func (f *fakeAuthorizeStorager) FetchProductTokens(ctx context.Context, product *ibasic.Product) ([]*iauth.Token, error) {
	rst := []*iauth.Token{}
	for _, one := range sharedTokens {
		for _, pid := range f.tokenProducts[one.ID] {
			if pid == product.ID {
				rst = append(rst, one)
			}
		}
	}
	return rst, nil
}

// tokensRef is wired by TestMain to let the fake list tokens per product
var sharedTokens map[int64]*iauth.Token

func (f *fakeAuthorizeStorager) IsTokenProductGranted(ctx context.Context, token *iauth.Token, product *ibasic.Product) (bool, error) {
	for _, pid := range f.tokenProducts[token.ID] {
		if pid == product.ID {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeAuthorizeStorager) FetchTokenProduct(ctx context.Context, token *iauth.Token) (*ibasic.Product, error) {
	for _, pid := range f.tokenProducts[token.ID] {
		return &ibasic.Product{ID: pid}, nil
	}
	return nil, nil
}
func (f *fakeAuthorizeStorager) BatchFetchTokenProduct(ctx context.Context, tokens []*iauth.Token) (map[int64]*ibasic.Product, error) {
	return nil, nil
}

type fakeProductStorager struct {
	products map[int64]*ibasic.Product
}

func (f *fakeProductStorager) FetchProducts(ctx context.Context, param *ibasic.ProductFilter) ([]*ibasic.Product, error) {
	rst := []*ibasic.Product{}
	for _, one := range f.products {
		if param != nil && param.Name != nil && *param.Name != one.Name {
			continue
		}
		rst = append(rst, one)
	}
	return rst, nil
}
func (f *fakeProductStorager) CreateProduct(ctx context.Context, param *ibasic.ProductParam) error {
	return nil
}
func (f *fakeProductStorager) UpdateProduct(ctx context.Context, old *ibasic.Product, param *ibasic.ProductParam) error {
	return nil
}
func (f *fakeProductStorager) DeleteProduct(ctx context.Context, product *ibasic.Product) error {
	return nil
}

var testServer *httptest.Server

func TestMain(m *testing.M) {
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SkipTokenValidate: true, SessionExpireInDay: 10},
	}

	authStorager := newFakeAuthenticateStorager()
	authzStorager := newFakeAuthorizeStorager()
	sharedTokens = authStorager.tokens

	container.AuthenticateManager = iauth.NewAuthenticateManager(fakeTxn{}, authStorager, authzStorager)
	container.AuthorizeManager = iauth.NewAuthorizeManager(fakeTxn{}, authzStorager)
	container.ProductManager = ibasic.NewProductManager(fakeTxn{}, &fakeProductStorager{
		products: map[int64]*ibasic.Product{10: {ID: 10, Name: "product-demo"}},
	})

	router := mux.NewRouter()
	openapi_v1.RegisterEndpoints(router)
	testServer = httptest.NewServer(middleware.MCRecovery.Middleware(router))

	code := m.Run()
	testServer.Close()
	os.Exit(code)
}

type apiResponse struct {
	ErrNum int             `json:"ErrNum"`
	ErrMsg string          `json:"ErrMsg"`
	Data   json.RawMessage `json:"Data"`
}

func doRequest(t *testing.T, method, path string, body interface{}) (int, apiResponse) {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		bs, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body failed: %v", err)
		}
		reader = bytes.NewReader(bs)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequest(method, testServer.URL+path, reader)
	if err != nil {
		t.Fatalf("new request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request failed: %v", err)
	}
	defer resp.Body.Close()

	var ar apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		t.Fatalf("decode response failed: %v", err)
	}
	return resp.StatusCode, ar
}

func TestAuthHTTPIntegration(t *testing.T) {
	// create user
	code, ar := doRequest(t, http.MethodPost, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": "user_demo",
		"password":  "password123",
		"is_admin":  false,
		"type":      "normal",
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("create user want 200, got %d, %+v", code, ar)
	}

	// create user missing password (type=normal) -> 422
	_, ar = doRequest(t, http.MethodPost, "/open-api/v1/auth/users", map[string]interface{}{
		"user_name": "no_pass",
		"is_admin":  false,
	})
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422, got %+v", ar)
	}

	// login and get session key
	code, ar = doRequest(t, http.MethodPost, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": "user_demo",
		"password":  "password123",
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("login want 200, got %d, %+v", code, ar)
	}
	var sessionData map[string]interface{}
	if err := json.Unmarshal(ar.Data, &sessionData); err != nil {
		t.Fatalf("unmarshal session data failed: %v", err)
	}
	sessionKey, _ := sessionData["session_key"].(string)
	if sessionKey == "" {
		t.Fatal("want session_key in login response")
	}

	// login with wrong password -> 401
	_, ar = doRequest(t, http.MethodPost, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": "user_demo",
		"password":  "wrong",
	})
	if ar.ErrNum != 401 {
		t.Fatalf("want ErrNum 401, got %+v", ar)
	}

	// destroy session key
	code, ar = doRequest(t, http.MethodDelete, "/open-api/v1/auth/session-keys/"+sessionKey, nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("destroy session key want 200, got %d, %+v", code, ar)
	}

	// reset password (visitor is not the target user, old password not required)
	code, ar = doRequest(t, http.MethodPatch, "/open-api/v1/auth/users/user_demo/passwd", map[string]interface{}{
		"password": "newpassword1",
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("reset password want 200, got %d, %+v", code, ar)
	}

	// old password no longer works
	_, ar = doRequest(t, http.MethodPost, "/open-api/v1/auth/session-keys", map[string]interface{}{
		"user_name": "user_demo",
		"password":  "password123",
	})
	if ar.ErrNum != 401 {
		t.Fatalf("want ErrNum 401 with old password, got %+v", ar)
	}

	// set admin
	code, ar = doRequest(t, http.MethodPatch, "/open-api/v1/auth/users/user_demo/is_admin", map[string]interface{}{
		"is_admin": true,
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("set is_admin want 200, got %d, %+v", code, ar)
	}

	// create token bound to product
	code, ar = doRequest(t, http.MethodPost, "/open-api/v1/auth/tokens", map[string]interface{}{
		"name":         "token_demo",
		"scope":        "Product",
		"product_name": "product-demo",
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("create token want 200, got %d, %+v", code, ar)
	}
	var tokenData map[string]interface{}
	if err := json.Unmarshal(ar.Data, &tokenData); err != nil {
		t.Fatalf("unmarshal token data failed: %v", err)
	}
	if tokenData["token"] == "" {
		t.Fatal("want token value in response")
	}

	// token list
	code, ar = doRequest(t, http.MethodGet, "/open-api/v1/auth/tokens", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("token list want 200, got %d, %+v", code, ar)
	}
	var tokens []map[string]interface{}
	if err := json.Unmarshal(ar.Data, &tokens); err != nil || len(tokens) != 1 {
		t.Fatalf("want 1 token, got %v, err: %v", tokens, err)
	}

	// delete token
	code, ar = doRequest(t, http.MethodDelete, "/open-api/v1/auth/tokens/token_demo", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("delete token want 200, got %d, %+v", code, ar)
	}

	// delete user
	code, ar = doRequest(t, http.MethodDelete, "/open-api/v1/auth/users/user_demo", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("delete user want 200, got %d, %+v", code, ar)
	}
}
