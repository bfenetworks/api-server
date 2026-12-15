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

package route_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"

	"github.com/bfenetworks/api-server/endpoints/middleware"
	"github.com/bfenetworks/api-server/endpoints/openapi_v1"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/icluster_conf"
	"github.com/bfenetworks/api-server/model/iroute_conf"
	"github.com/bfenetworks/api-server/stateful"
	"github.com/bfenetworks/api-server/stateful/container"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }

type fakeRouteRuleStorager struct {
	rules map[int64]*iroute_conf.ProductRouteRule
}

func (f *fakeRouteRuleStorager) UpsertProductRule(ctx context.Context, product *ibasic.Product, rule *iroute_conf.ProductRouteRule) error {
	f.rules[product.ID] = rule
	return nil
}

func (f *fakeRouteRuleStorager) FetchProductRule(ctx context.Context, product *ibasic.Product, clusterList []*icluster_conf.Cluster) (*iroute_conf.ProductRouteRule, error) {
	return f.rules[product.ID], nil
}

func (f *fakeRouteRuleStorager) FetchRoutRules(ctx context.Context, products []*ibasic.Product, clusterList []*icluster_conf.Cluster) (map[int64]*iroute_conf.ProductRouteRule, error) {
	rst := map[int64]*iroute_conf.ProductRouteRule{}
	for _, p := range products {
		if rule, ok := f.rules[p.ID]; ok {
			rst[p.ID] = rule
		}
	}
	return rst, nil
}

type fakeClusterStorager struct {
	clusters []*icluster_conf.Cluster
}

func (f *fakeClusterStorager) FetchCluster(ctx context.Context, param *icluster_conf.ClusterFilter) (*icluster_conf.Cluster, error) {
	for _, one := range f.clusters {
		if param.Name != nil && *param.Name == one.Name {
			return one, nil
		}
	}
	return nil, nil
}

func (f *fakeClusterStorager) FetchClusterList(ctx context.Context, param *icluster_conf.ClusterFilter) ([]*icluster_conf.Cluster, error) {
	if param == nil || len(param.Names) == 0 {
		return f.clusters, nil
	}
	rst := []*icluster_conf.Cluster{}
	for _, name := range param.Names {
		for _, one := range f.clusters {
			if one.Name == name {
				rst = append(rst, one)
			}
		}
	}
	return rst, nil
}

func (fakeClusterStorager) ClusterUpdate(ctx context.Context, product *ibasic.Product, old *icluster_conf.Cluster, param *icluster_conf.ClusterParam) error {
	return nil
}
func (fakeClusterStorager) ClusterCreate(ctx context.Context, product *ibasic.Product, param *icluster_conf.ClusterParam, subClusters []*icluster_conf.SubCluster) (int64, error) {
	return 0, nil
}
func (fakeClusterStorager) ClusterDelete(ctx context.Context, product *ibasic.Product, cluster *icluster_conf.Cluster) error {
	return nil
}
func (fakeClusterStorager) BindSubCluster(ctx context.Context, cluster *icluster_conf.Cluster, appendSubClusters, unbindSubClusters []*icluster_conf.SubCluster) error {
	return nil
}

type fakeProductStorager struct{}

func (fakeProductStorager) FetchProducts(ctx context.Context, param *ibasic.ProductFilter) ([]*ibasic.Product, error) {
	if param != nil && param.Name != nil && *param.Name != "product-demo" {
		return nil, nil
	}
	return []*ibasic.Product{{ID: 10, Name: "product-demo"}}, nil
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

type fakeDomainStorager struct{}

func (fakeDomainStorager) FetchDomains(ctx context.Context, param *iroute_conf.DomainFilter) ([]*iroute_conf.Domain, error) {
	return nil, nil
}
func (fakeDomainStorager) CreateDomain(ctx context.Context, product *ibasic.Product, param *iroute_conf.DomainParam) error {
	return nil
}
func (fakeDomainStorager) DeleteDomain(ctx context.Context, product *ibasic.Product, domain *iroute_conf.Domain) error {
	return nil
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

	container.ProductManager = ibasic.NewProductManager(fakeTxn{}, fakeProductStorager{})
	container.AuthorizeManager = iauth.NewAuthorizeManager(fakeTxn{}, fakeAuthorizeStorager{})

	domainStorager := fakeDomainStorager{}
	routeRuleStorager := &fakeRouteRuleStorager{rules: map[int64]*iroute_conf.ProductRouteRule{}}
	clusterStorager := &fakeClusterStorager{clusters: []*icluster_conf.Cluster{
		{ID: 1, Name: "cluster-demo", Ready: true},
	}}
	container.RouteRuleManager = iroute_conf.NewRouteRuleManager(
		fakeTxn{}, routeRuleStorager, clusterStorager, fakeProductStorager{}, nil, domainStorager,
	)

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

func routeUpsertBody(clusterName string) map[string]interface{} {
	return map[string]interface{}{
		"basic_forward_rules": []map[string]interface{}{
			{
				"host_names":   []string{"a.com"},
				"paths":        []string{"/aaa"},
				"cluster_name": "GO_TO_ADVANCED_RULES",
			},
		},
		"forward_rules": []map[string]interface{}{
			{
				"name":         "rule1",
				"expression":   "req_host_in(\"b.com\")",
				"cluster_name": clusterName,
			},
			{
				"name":         "default",
				"expression":   "default_t()",
				"cluster_name": clusterName,
			},
		},
	}
}

func TestRouteUpsertAndList(t *testing.T) {
	code, ar := doRequest(t, http.MethodPatch, "/open-api/v1/products/product-demo/routes", routeUpsertBody("cluster-demo"))
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("upsert want 200, got %d, %+v", code, ar)
	}

	code, ar = doRequest(t, http.MethodGet, "/open-api/v1/products/product-demo/routes", nil)
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("list want 200, got %d, %+v", code, ar)
	}
	var data map[string]interface{}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		t.Fatalf("unmarshal routes failed: %v", err)
	}
	rules, _ := data["forward_rules"].([]interface{})
	if len(rules) != 2 {
		t.Fatalf("want 2 forward rules, got %v", data)
	}
}

func TestRouteUpsertClusterNotExist(t *testing.T) {
	_, ar := doRequest(t, http.MethodPatch, "/open-api/v1/products/product-demo/routes", routeUpsertBody("no-such-cluster"))
	if ar.ErrNum != 500 {
		t.Fatalf("want ErrNum 500, got %+v", ar)
	}
}

func TestRouteUpsertProductNotExist(t *testing.T) {
	_, ar := doRequest(t, http.MethodPatch, "/open-api/v1/products/nothing/routes", routeUpsertBody("cluster-demo"))
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422, got %+v", ar)
	}
}

func TestExpressionVerify(t *testing.T) {
	code, ar := doRequest(t, http.MethodPatch, "/open-api/v1/expression/verify", map[string]interface{}{
		"expression": `default_t()`,
	})
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("verify valid expression want 200, got %d, %+v", code, ar)
	}
	if len(ar.Data) != 0 && string(ar.Data) != "null" {
		t.Fatalf("want null Data for valid expression, got %s", ar.Data)
	}

	_, ar = doRequest(t, http.MethodPatch, "/open-api/v1/expression/verify", map[string]interface{}{
		"expression": `req_host_in(`,
	})
	if ar.ErrNum == 200 {
		t.Fatalf("want failure for invalid expression, got %+v", ar)
	}
}
