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

package iroute_conf_test

import (
	"context"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/icluster_conf"
	"github.com/bfenetworks/api-server/model/iroute_conf"
	"github.com/bfenetworks/api-server/model/iversion_control"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }
func pint(i int) *int       { return &i }

type fakeDomainStorager struct {
	domains map[int64]*iroute_conf.Domain
	nextID  int64
}

func newFakeDomainStorager() *fakeDomainStorager {
	return &fakeDomainStorager{domains: map[int64]*iroute_conf.Domain{}, nextID: 100}
}

func (f *fakeDomainStorager) FetchDomains(ctx context.Context, param *iroute_conf.DomainFilter) ([]*iroute_conf.Domain, error) {
	rst := []*iroute_conf.Domain{}
	for _, one := range f.domains {
		if param != nil {
			if param.Name != nil && *param.Name != one.Name {
				continue
			}
			if param.Product != nil && param.Product.ID != one.ProductID {
				continue
			}
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeDomainStorager) CreateDomain(ctx context.Context, product *ibasic.Product, param *iroute_conf.DomainParam) error {
	f.nextID++
	f.domains[f.nextID] = &iroute_conf.Domain{
		ID:        f.nextID,
		Name:      *param.Name,
		ProductID: product.ID,
	}
	return nil
}

func (f *fakeDomainStorager) DeleteDomain(ctx context.Context, product *ibasic.Product, domain *iroute_conf.Domain) error {
	delete(f.domains, domain.ID)
	return nil
}

// --- fakes required by RouteRuleManager (used by DomainManager.BeUsed) ---

type fakeClusterStorager struct{}

func (fakeClusterStorager) FetchCluster(ctx context.Context, param *icluster_conf.ClusterFilter) (*icluster_conf.Cluster, error) {
	return nil, nil
}
func (fakeClusterStorager) FetchClusterList(ctx context.Context, param *icluster_conf.ClusterFilter) ([]*icluster_conf.Cluster, error) {
	return nil, nil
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

type fakeVersionControlStorager struct{}

func (fakeVersionControlStorager) UpsertConfigLastExportedVersion(ctx context.Context, ed *iversion_control.ExportData) (string, error) {
	return ed.CalculateVersion()
}

func newDomainManager() *iroute_conf.DomainManager {
	domainStorager := newFakeDomainStorager()
	routeRuleManager := iroute_conf.NewRouteRuleManager(
		fakeTxn{}, fakeRouteRuleStorager{}, fakeClusterStorager{}, nil, nil, domainStorager,
	)
	return iroute_conf.NewDomainManager(fakeTxn{}, domainStorager, routeRuleManager)
}

func TestDomainLifecycle(t *testing.T) {
	manager := newDomainManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("a.com")}); err != nil {
		t.Fatalf("CreateDomain failed: %v", err)
	}

	list, err := manager.DomainList(ctx, &iroute_conf.DomainFilter{Product: product})
	if err != nil || len(list) != 1 {
		t.Fatalf("want 1 domain, got %d, err: %v", len(list), err)
	}

	if err := manager.DeleteDomain(ctx, product, list[0]); err != nil {
		t.Fatalf("DeleteDomain failed: %v", err)
	}
	list, _ = manager.DomainList(ctx, &iroute_conf.DomainFilter{Product: product})
	if len(list) != 0 {
		t.Fatalf("want 0 domain after delete, got %d", len(list))
	}
}

func TestDomainCreateDuplicate(t *testing.T) {
	manager := newDomainManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("dup.com")}); err != nil {
		t.Fatalf("CreateDomain failed: %v", err)
	}
	err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("dup.com")})
	if err == nil {
		t.Fatal("want duplicate error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 555 {
		t.Fatalf("want ErrNo 555, got %d", rr.ErrNo)
	}
}

func TestDomainCreateWildcardCoverRejected(t *testing.T) {
	manager := newDomainManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("*.abc.com")}); err != nil {
		t.Fatalf("CreateDomain failed: %v", err)
	}

	// a.b.abc.com is NOT covered (different label count), allowed
	if err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("a.b.abc.com")}); err != nil {
		t.Fatalf("CreateDomain a.b.abc.com should be allowed: %v", err)
	}

	// x.abc.com is covered by wildcard, rejected
	err := manager.CreateDomain(ctx, product, &iroute_conf.DomainParam{Name: pstr("x.abc.com")})
	if err == nil {
		t.Fatal("want wildcard cover error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 500 {
		t.Fatalf("want ErrNo 500 (model error), got %d", rr.ErrNo)
	}
}
