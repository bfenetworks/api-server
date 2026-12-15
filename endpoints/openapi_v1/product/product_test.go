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

package product_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"

	"github.com/bfenetworks/api-server/endpoints/middleware"
	"github.com/bfenetworks/api-server/endpoints/openapi_v1"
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

type fakeProductStorager struct {
	products map[int64]*ibasic.Product
	nextID   int64
}

func newFakeProductStorager() *fakeProductStorager {
	return &fakeProductStorager{products: map[int64]*ibasic.Product{}, nextID: 100}
}

func (f *fakeProductStorager) FetchProducts(ctx context.Context, param *ibasic.ProductFilter) ([]*ibasic.Product, error) {
	rst := []*ibasic.Product{}
	for _, one := range f.products {
		if param != nil {
			if param.ID != nil && *param.ID != one.ID {
				continue
			}
			if param.Name != nil && *param.Name != one.Name {
				continue
			}
			if param.NeID != nil && *param.NeID == one.ID {
				continue
			}
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeProductStorager) CreateProduct(ctx context.Context, param *ibasic.ProductParam) error {
	f.nextID++
	f.products[f.nextID] = &ibasic.Product{
		ID:          f.nextID,
		Name:        *param.Name,
		Description: derefStr(param.Description),
		MailList:    param.MailList,
		PhoneList:   param.PhoneList,
	}
	return nil
}

func (f *fakeProductStorager) UpdateProduct(ctx context.Context, old *ibasic.Product, param *ibasic.ProductParam) error {
	one, ok := f.products[old.ID]
	if !ok {
		return fmt.Errorf("product not exist")
	}
	if param.Description != nil {
		one.Description = *param.Description
	}
	return nil
}

func (f *fakeProductStorager) DeleteProduct(ctx context.Context, product *ibasic.Product) error {
	delete(f.products, product.ID)
	return nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

type fakeAuthorizeStorager struct{}

func (fakeAuthorizeStorager) UnbindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	return nil
}
func (fakeAuthorizeStorager) UnbindUserAllProduct(ctx context.Context, user *iauth.User) error {
	return nil
}
func (fakeAuthorizeStorager) BindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	return nil
}
func (fakeAuthorizeStorager) FetchUserProducts(ctx context.Context, user *iauth.User) ([]*ibasic.Product, error) {
	return nil, nil
}
func (fakeAuthorizeStorager) FetchProductUsers(ctx context.Context, product *ibasic.Product) ([]*iauth.User, error) {
	return nil, nil
}
func (fakeAuthorizeStorager) UpdateUserScopes(ctx context.Context, user *iauth.User, scopes []string) error {
	return nil
}
func (fakeAuthorizeStorager) IsUserProductGranted(ctx context.Context, user *iauth.User, product *ibasic.Product) (bool, error) {
	return true, nil
}
func (fakeAuthorizeStorager) UnbindTokenAllProduct(ctx context.Context, token *iauth.Token) error {
	return nil
}
func (fakeAuthorizeStorager) BindTokenProduct(ctx context.Context, token *iauth.Token, product *ibasic.Product) error {
	return nil
}
func (fakeAuthorizeStorager) FetchProductTokens(ctx context.Context, product *ibasic.Product) ([]*iauth.Token, error) {
	return nil, nil
}
func (fakeAuthorizeStorager) IsTokenProductGranted(ctx context.Context, token *iauth.Token, product *ibasic.Product) (bool, error) {
	return true, nil
}
func (fakeAuthorizeStorager) FetchTokenProduct(ctx context.Context, token *iauth.Token) (*ibasic.Product, error) {
	return nil, nil
}
func (fakeAuthorizeStorager) BatchFetchTokenProduct(ctx context.Context, tokens []*iauth.Token) (map[int64]*ibasic.Product, error) {
	return nil, nil
}

var testServer *httptest.Server

func TestMain(m *testing.M) {
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SkipTokenValidate: true, SessionExpireInDay: 10},
	}

	container.ProductManager = ibasic.NewProductManager(fakeTxn{}, newFakeProductStorager())
	container.AuthorizeManager = iauth.NewAuthorizeManager(fakeTxn{}, fakeAuthorizeStorager{})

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

func TestProductHTTPIntegration(t *testing.T) {
	// create
	code, ar := doRequest(t, http.MethodPost, "/open-api/v1/products", map[string]interface{}{
		"name":        "product-demo",
		"description": "demo",
		"mail_list":   []string{"op@bfenetwork.com"},
		"phone_list":  []string{"13512341234"},
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("want 200, got %d, %+v", code, ar)
	}

	// duplicate create -> 555
	_, ar = doRequest(t, http.MethodPost, "/open-api/v1/products", map[string]interface{}{
		"name": "product-demo",
	})
	if ar.ErrNum != 555 {
		t.Fatalf("want ErrNum 555, got %+v", ar)
	}

	// invalid param (name too short) -> 422
	_, ar = doRequest(t, http.MethodPost, "/open-api/v1/products", map[string]interface{}{
		"name": "x",
	})
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422, got %+v", ar)
	}

	// list
	code, ar = doRequest(t, http.MethodGet, "/open-api/v1/products", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("list want 200, got %d, %+v", code, ar)
	}
	var list []map[string]interface{}
	if err := json.Unmarshal(ar.Data, &list); err != nil {
		t.Fatalf("unmarshal list failed: %v", err)
	}
	if len(list) != 1 || list[0]["name"] != "product-demo" {
		t.Fatalf("want 1 product-demo, got %v", list)
	}

	// get one
	code, ar = doRequest(t, http.MethodGet, "/open-api/v1/products/product-demo", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("get want 200, got %d, %+v", code, ar)
	}

	// update
	code, ar = doRequest(t, http.MethodPatch, "/open-api/v1/products/product-demo", map[string]interface{}{
		"description": "demo2",
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("update want 200, got %d, %+v", code, ar)
	}
	var one map[string]interface{}
	if err := json.Unmarshal(ar.Data, &one); err != nil {
		t.Fatalf("unmarshal one failed: %v", err)
	}
	if one["description"] != "demo2" {
		t.Fatalf("want description demo2, got %v", one["description"])
	}

	// get not exist -> product probe rejects with 422
	_, ar = doRequest(t, http.MethodGet, "/open-api/v1/products/nothing", nil)
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422, got %+v", ar)
	}

	// delete
	code, ar = doRequest(t, http.MethodDelete, "/open-api/v1/products/product-demo", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("delete want 200, got %d, %+v", code, ar)
	}

	// list empty
	_, ar = doRequest(t, http.MethodGet, "/open-api/v1/products", nil)
	list = nil
	if err := json.Unmarshal(ar.Data, &list); err != nil || len(list) != 0 {
		t.Fatalf("want empty list, got %v, err: %v", list, err)
	}
}
