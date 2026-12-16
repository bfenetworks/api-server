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

package innerapi_v1_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gorilla/mux"

	"github.com/bfenetworks/api-server/endpoints/innerapi_v1"
	"github.com/bfenetworks/api-server/endpoints/middleware"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/icluster_conf"
	"github.com/bfenetworks/api-server/model/iroute_conf"
	"github.com/bfenetworks/api-server/model/iversion_control"
	"github.com/bfenetworks/api-server/stateful"
	"github.com/bfenetworks/api-server/stateful/container"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }

// --- fakes ---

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

type fakeSubClusterStorager struct{}

func (fakeSubClusterStorager) FetchSubClusterList(ctx context.Context, param *icluster_conf.SubClusterFilter) ([]*icluster_conf.SubCluster, error) {
	return nil, nil
}
func (fakeSubClusterStorager) CreateSubCluster(ctx context.Context, param *icluster_conf.SubClusterParam) error {
	return nil
}
func (fakeSubClusterStorager) DeleteSubCluster(ctx context.Context, param *icluster_conf.SubCluster) error {
	return nil
}
func (fakeSubClusterStorager) UpdateSubCluster(ctx context.Context, one *icluster_conf.SubCluster, param *icluster_conf.SubClusterParam) error {
	return nil
}

type fakeBFEClusterStorager struct{}

func (fakeBFEClusterStorager) FetchBFEClusters(ctx context.Context, param *ibasic.BFEClusterFilter) ([]*ibasic.BFECluster, error) {
	if param != nil && param.Name != nil && *param.Name != "bfe-cluster1.sk" {
		return nil, nil
	}
	return []*ibasic.BFECluster{{ID: 1, Name: "bfe-cluster1.sk", Pool: "BFE.pool1"}}, nil
}
func (fakeBFEClusterStorager) CreateBFECluster(ctx context.Context, param *ibasic.BFEClusterParam) error {
	return nil
}
func (fakeBFEClusterStorager) DeleteBFECluster(ctx context.Context, param *ibasic.BFECluster) error {
	return nil
}

type fakeVersionControlStorager struct {
	signs    map[string]string
	versions map[string]string
}

func newFakeVersionControlStorager() *fakeVersionControlStorager {
	return &fakeVersionControlStorager{signs: map[string]string{}, versions: map[string]string{}}
}

func (f *fakeVersionControlStorager) UpsertConfigLastExportedVersion(ctx context.Context, ed *iversion_control.ExportData) (string, error) {
	if f.signs[ed.Topic] == ed.DataSignWithoutVersion {
		return f.versions[ed.Topic], nil
	}
	version, err := ed.CalculateVersion()
	if err != nil {
		return "", err
	}
	f.signs[ed.Topic] = ed.DataSignWithoutVersion
	f.versions[ed.Topic] = version
	return version, nil
}

type fakeExtraFileStorager struct {
	files map[string][]byte
}

func (f *fakeExtraFileStorager) CreateExtraFile(ctx context.Context, p *ibasic.Product, params ...*ibasic.ExtraFileParam) error {
	return nil
}
func (f *fakeExtraFileStorager) DeleteExtraFile(ctx context.Context, filter *ibasic.ExtraFileFilter) error {
	return nil
}
func (f *fakeExtraFileStorager) FetchExtraFiles(ctx context.Context, filter *ibasic.ExtraFileFilter) ([]*ibasic.ExtraFile, error) {
	rst := []*ibasic.ExtraFile{}
	if filter.Name != nil {
		if content, ok := f.files[*filter.Name]; ok {
			rst = append(rst, &ibasic.ExtraFile{Name: *filter.Name, Content: content})
		}
		return rst, nil
	}
	for name, content := range f.files {
		rst = append(rst, &ibasic.ExtraFile{Name: name, Content: content})
	}
	return rst, nil
}

type fakeProductStorager struct{}

func (fakeProductStorager) FetchProducts(ctx context.Context, param *ibasic.ProductFilter) ([]*ibasic.Product, error) {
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

type fakeRouteRuleStorager struct{}

func (fakeRouteRuleStorager) UpsertProductRule(ctx context.Context, product *ibasic.Product, rule *iroute_conf.ProductRouteRule) error {
	return nil
}
func (fakeRouteRuleStorager) FetchProductRule(ctx context.Context, product *ibasic.Product, clusterList []*icluster_conf.Cluster) (*iroute_conf.ProductRouteRule, error) {
	return nil, nil
}
func (fakeRouteRuleStorager) FetchRoutRules(ctx context.Context, products []*ibasic.Product, clusterList []*icluster_conf.Cluster) (map[int64]*iroute_conf.ProductRouteRule, error) {
	return nil, nil
}

type fakeDomainStorager struct{}

func (fakeDomainStorager) FetchDomains(ctx context.Context, param *iroute_conf.DomainFilter) ([]*iroute_conf.Domain, error) {
	return []*iroute_conf.Domain{{ID: 1, ProductID: 10, Name: "a.com"}}, nil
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

// --- test server ---

var testServer *httptest.Server
var vcs *fakeVersionControlStorager

func TestMain(m *testing.M) {
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SkipTokenValidate: true, SessionExpireInDay: 10},
	}
	container.AuthorizeManager = iauth.NewAuthorizeManager(fakeTxn{}, fakeAuthorizeStorager{})

	vcs = newFakeVersionControlStorager()
	vcm := iversion_control.NewVersionControllerManager(fakeTxn{}, vcs)

	clusterStorager := &fakeClusterStorager{clusters: []*icluster_conf.Cluster{
		{
			ID:        1,
			Name:      "cluster-demo",
			Ready:     true,
			ProductID: 10,
			Basic: &icluster_conf.ClusterBasic{
				Connection: &icluster_conf.ClusterBasicConnection{MaxIdleConnPerRs: 0},
				Retries:    &icluster_conf.ClusterBasicRetries{MaxRetryInSubcluster: 2, MaxRetryCrossSubcluster: 0},
				Buffers:    &icluster_conf.ClusterBasicBuffers{ReqWriteBufferSize: 512},
				Timeouts: &icluster_conf.ClusterBasicTimeouts{
					TimeoutConnServ: 50000, TimeoutResponseHeader: 50000,
					TimeoutReadbodyClient: 30000, TimeoutReadClientAgain: 30000, TimeoutWriteClient: 60000,
				},
			},
			StickySessions: &icluster_conf.ClusterStickySessions{
				SessionSticky: true, HashStrategy: 1, HashHeader: "Cookie:USERID",
			},
			PassiveHealthCheck: &icluster_conf.ClusterPassiveHealthCheck{
				Interval: 1000, Failnum: 10, Statuscode: 200, Host: "a.com", Uri: "/",
			},
			SubClusters: []*icluster_conf.SubCluster{
				{
					ID:   1,
					Name: "sub1",
					InstancePool: &icluster_conf.Pool{
						ID:   1,
						Name: "product-demo.pool1",
						Instances: []icluster_conf.Instance{
							{HostName: "h1", IP: "10.0.0.1", Port: 80, Weight: 1},
						},
					},
				},
			},
			Scheduler: map[string]map[string]int{
				"bfe-cluster1.sk": {"sub1": 100, "GSLB_BLACKHOLE": 0},
			},
		},
	}}
	container.ClusterManager = icluster_conf.NewClusterManager(
		fakeTxn{}, clusterStorager, fakeSubClusterStorager{}, fakeBFEClusterStorager{}, vcm, nil,
	)

	container.ExtraFileManager = ibasic.NewExtraFileManager(&fakeExtraFileStorager{
		files: map[string][]byte{"module.data": []byte("module content")},
	})

	domainStorager := fakeDomainStorager{}
	container.RouteRuleManager = iroute_conf.NewRouteRuleManager(
		fakeTxn{}, fakeRouteRuleStorager{}, clusterStorager, fakeProductStorager{}, vcm, domainStorager,
	)

	router := mux.NewRouter()
	innerapi_v1.RegisterRouter(router)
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

func doJSONRequest(t *testing.T, method, path string) (int, apiResponse) {
	t.Helper()
	resp, err := http.Get(testServer.URL + path)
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

func TestClusterTableExportAndIncrementalSync(t *testing.T) {
	// invalid version format -> 422
	_, ar := doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/cluster_table?version=abc")
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422 for illegal version, got %+v", ar)
	}

	code, ar := doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/cluster_table")
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("export want 200, got %d, %+v", code, ar)
	}
	var data map[string]interface{}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		t.Fatalf("unmarshal cluster table failed: %v", err)
	}
	if data["Version"] == "" || data["Version"] == nil {
		t.Fatalf("want version in export data, got %v", data)
	}
	version, _ := data["Version"].(string)
	config, _ := data["Config"].(map[string]interface{})
	if _, ok := config["cluster-demo"]; !ok {
		t.Fatalf("want cluster-demo in Config, got %v", config)
	}

	// incremental pull with same version -> no Data
	_, ar = doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/cluster_table?version="+version)
	if ar.ErrNum != 200 {
		t.Fatalf("incremental pull want 200, got %+v", ar)
	}
	if len(ar.Data) != 0 && string(ar.Data) != "null" {
		t.Fatalf("want empty Data for unchanged config, got %s", ar.Data)
	}
}

func TestGSLBExport(t *testing.T) {
	// missing bfe_cluster -> 422
	_, ar := doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/gslb")
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422, got %+v", ar)
	}

	// invalid bfe_cluster format -> 422
	_, ar = doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster=bad%20name")
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422 for illegal bfe_cluster, got %+v", ar)
	}

	// invalid version format -> 422
	_, ar = doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster=bfe-cluster1.sk&version=abc")
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422 for illegal version, got %+v", ar)
	}

	// unknown bfe_cluster -> 422 (not exist)
	_, ar = doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster=unknown.sk")
	if ar.ErrNum != 422 {
		t.Fatalf("want ErrNum 422 for unknown bfe cluster, got %+v", ar)
	}

	// valid bfe_cluster -> 200 with weights
	code, ar := doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/gslb_data/gslb?bfe_cluster=bfe-cluster1.sk")
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("gslb export want 200, got %d, %+v", code, ar)
	}
	var data map[string]interface{}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		t.Fatalf("unmarshal gslb failed: %v", err)
	}
	if data["Hostname"] != "gslb.manual.com" {
		t.Fatalf("want gslb.manual.com, got %v", data["Hostname"])
	}
	clusters, _ := data["Clusters"].(map[string]interface{})
	weights, _ := clusters["cluster-demo"].(map[string]interface{})
	if weights["sub1"] != float64(100) {
		t.Fatalf("want sub1 weight 100, got %v", weights)
	}
}

func TestServerDataConfExport(t *testing.T) {
	code, ar := doJSONRequest(t, http.MethodGet, "/inner-api/v1/configs/tls_conf/server_data_conf")
	if code != http.StatusOK || ar.ErrNum != 200 {
		t.Fatalf("server_data_conf export want 200, got %d, %+v", code, ar)
	}
	var data map[string]interface{}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		t.Fatalf("unmarshal server_data_conf failed: %v", err)
	}
	for _, key := range []string{"Version", "HostTable", "RouteTable", "ClusterConf"} {
		if _, ok := data[key]; !ok {
			t.Fatalf("want %s in export data, got keys %v", key, data)
		}
	}
}

func TestExtraFilesExport(t *testing.T) {
	// existing file -> raw bytes
	resp, err := http.Get(testServer.URL + "/inner-api/v1/configs/extra_files/module.data")
	if err != nil {
		t.Fatalf("do request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("want application/octet-stream, got %s", ct)
	}
	body, _ := io.ReadAll(resp.Body)
	if !bytes.Equal(body, []byte("module content")) {
		t.Fatalf("want raw file content, got %s", body)
	}

	// missing file -> 404 JSON error
	code, ar := func() (int, apiResponse) {
		resp, err := http.Get(testServer.URL + "/inner-api/v1/configs/extra_files/nothing.data")
		if err != nil {
			t.Fatalf("do request failed: %v", err)
		}
		defer resp.Body.Close()
		var ar apiResponse
		if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		return resp.StatusCode, ar
	}()
	if code != http.StatusNotFound || ar.ErrNum != 404 {
		t.Fatalf("want 404, got %d, %+v", code, ar)
	}
}
