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

package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"

	"github.com/bfenetworks/api-server/endpoints/middleware"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/stateful"
	"github.com/bfenetworks/api-server/stateful/container"
)

func TestUserProbeNoHeaderPass(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/open-api/v1/products", nil)
	got, err := middleware.UserProbeAction(req)
	if err != nil {
		t.Fatalf("want pass without authorization header, got %v", err)
	}
	if got != req {
		t.Fatal("want original request returned")
	}
}

func TestUserProbeBadFormatHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/open-api/v1/products", nil)
	req.Header.Set("Authorization", "no-space-here")

	_, err := middleware.UserProbeAction(req)
	if err == nil {
		t.Fatal("want bad format error, got nil")
	}
	if !strings.Contains(err.Error(), "Bad Format Header Authorization") {
		t.Fatalf("want bad format message, got %v", err)
	}
}

func TestUserProbeSkipMode(t *testing.T) {
	old := stateful.DefaultConfig
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SkipTokenValidate: true},
	}
	defer func() { stateful.DefaultConfig = old }()

	req := httptest.NewRequest(http.MethodGet, "/open-api/v1/products", nil)
	req.Header.Set("Authorization", "Skip System")

	got, err := middleware.UserProbeAction(req)
	if err != nil {
		t.Fatalf("want skip mode pass, got %v", err)
	}
	if got.Context() == req.Context() {
		t.Fatal("want new request with visitor context")
	}
}

func TestProductProbeNoProductVars(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/open-api/v1/products", nil)
	got, err := middleware.ProductProbeAction(req)
	if err != nil {
		t.Fatalf("want pass without product vars, got %v", err)
	}
	if got != req {
		t.Fatal("want original request returned")
	}
}

func TestProductProbeProductNotExist(t *testing.T) {
	old := stateful.DefaultConfig
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SkipTokenValidate: true},
	}
	defer func() { stateful.DefaultConfig = old }()

	oldManager := container.ProductManager
	container.ProductManager = ibasic.NewProductManager(fakeTxn{}, fakeProductStorager{})
	defer func() { container.ProductManager = oldManager }()

	req := httptest.NewRequest(http.MethodGet, "/open-api/v1/products/nothing/domains", nil)
	req = mux.SetURLVars(req, map[string]string{"product_name": "nothing"})

	_, err := middleware.ProductProbeAction(req)
	if err == nil {
		t.Fatal("want product not exist error, got nil")
	}
	if !strings.Contains(err.Error(), "Product Not Exist") {
		t.Fatalf("want product not exist message, got %v", err)
	}
}

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

type fakeProductStorager struct{}

func (fakeProductStorager) FetchProducts(ctx context.Context, param *ibasic.ProductFilter) ([]*ibasic.Product, error) {
	return nil, nil
}
func (fakeProductStorager) CreateProduct(ctx context.Context, param *ibasic.ProductParam) error {
	return nil
}
func (fakeProductStorager) UpdateProduct(ctx context.Context, old *ibasic.Product, param *ibasic.ProductParam) error {
	return nil
}
func (fakeProductStorager) DeleteProduct(ctx context.Context, product *ibasic.Product) error {
	return nil
}
