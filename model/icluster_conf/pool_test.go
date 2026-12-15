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

package icluster_conf_test

import (
	"context"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/icluster_conf"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func pstr(s string) *string { return &s }

type fakePoolStorager struct {
	pools map[string]*icluster_conf.Pool
}

func newFakePoolStorager() *fakePoolStorager {
	return &fakePoolStorager{pools: map[string]*icluster_conf.Pool{}}
}

func (f *fakePoolStorager) FetchPool(ctx context.Context, name string) (*icluster_conf.Pool, error) {
	return f.pools[name], nil
}

func (f *fakePoolStorager) FetchPools(ctx context.Context, param *icluster_conf.PoolFilter) ([]*icluster_conf.Pool, error) {
	rst := []*icluster_conf.Pool{}
	for _, one := range f.pools {
		if param != nil && param.ProductID != nil && (one.Product == nil || one.Product.ID != *param.ProductID) {
			continue
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakePoolStorager) CreatePool(ctx context.Context, product *ibasic.Product, data *icluster_conf.PoolParam) (*icluster_conf.Pool, error) {
	f.pools[*data.Name] = &icluster_conf.Pool{
		ID:        int64(len(f.pools) + 100),
		Name:      *data.Name,
		Ready:     true,
		Product:   product,
		Instances: data.Instances,
	}
	if data.Tag != nil {
		f.pools[*data.Name].Tag = *data.Tag
	}
	return f.pools[*data.Name], nil
}

func (f *fakePoolStorager) UpdatePool(ctx context.Context, oldData *icluster_conf.Pool, diff *icluster_conf.PoolParam) error {
	one, ok := f.pools[oldData.Name]
	if !ok {
		return xerror.WrapRecordNotExist("Pool")
	}
	if diff.Instances != nil {
		one.Instances = diff.Instances
	}
	return nil
}

func (f *fakePoolStorager) DeletePool(ctx context.Context, pool *icluster_conf.Pool) error {
	delete(f.pools, pool.Name)
	return nil
}

func demoInstances() []icluster_conf.Instance {
	return []icluster_conf.Instance{
		{
			HostName: "hostname1",
			IP:       "10.70.29.3",
			Weight:   1,
			Port:     80,
			Ports:    map[string]int{"Default": 80},
			Tags:     map[string]string{"tag1": "val1"},
		},
	}
}

func TestPoolCreateWithPrefixAutoCompletion(t *testing.T) {
	manager := icluster_conf.NewPoolManager(fakeTxn{}, newFakePoolStorager(), nil, nil)
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	// short name gets product prefix auto-completed
	one, err := manager.CreateProductPool(ctx, product, &icluster_conf.PoolParam{
		Name:      pstr("pool1"),
		Instances: demoInstances(),
	})
	if err != nil {
		t.Fatalf("CreateProductPool failed: %v", err)
	}
	if one.Name != "product1.pool1" {
		t.Fatalf("want product1.pool1, got %s", one.Name)
	}

	// full name with matching prefix accepted
	if _, err := manager.CreateProductPool(ctx, product, &icluster_conf.PoolParam{
		Name:      pstr("product1.pool2"),
		Instances: demoInstances(),
	}); err != nil {
		t.Fatalf("CreateProductPool with full name failed: %v", err)
	}

	// mismatched prefix rejected
	if _, err := manager.CreateProductPool(ctx, product, &icluster_conf.PoolParam{
		Name:      pstr("other.pool3"),
		Instances: demoInstances(),
	}); err == nil {
		t.Fatal("want prefix mismatch error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 422 {
		t.Fatalf("want ErrNo 422, got %d", rr.ErrNo)
	}
}

func TestPoolCreateDuplicate(t *testing.T) {
	manager := icluster_conf.NewPoolManager(fakeTxn{}, newFakePoolStorager(), nil, nil)
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	param := &icluster_conf.PoolParam{Name: pstr("product1.dup"), Instances: demoInstances()}
	if _, err := manager.CreateProductPool(ctx, product, param); err != nil {
		t.Fatalf("CreateProductPool failed: %v", err)
	}

	param2 := &icluster_conf.PoolParam{Name: pstr("product1.dup"), Instances: demoInstances()}
	if _, err := manager.CreateProductPool(ctx, product, param2); err == nil {
		t.Fatal("want duplicate pool error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 555 {
		t.Fatalf("want ErrNo 555, got %d", rr.ErrNo)
	}
}

func TestBFEPoolCreateAndFetch(t *testing.T) {
	manager := icluster_conf.NewPoolManager(fakeTxn{}, newFakePoolStorager(), nil, nil)
	ctx := context.Background()

	one, err := manager.CreateBFEPool(ctx, &icluster_conf.PoolParam{
		Name:      pstr("BFE.pool1"),
		Instances: demoInstances(),
	})
	if err != nil {
		t.Fatalf("CreateBFEPool failed: %v", err)
	}
	if one.Name != "BFE.pool1" {
		t.Fatalf("want BFE.pool1, got %s", one.Name)
	}

	got, err := manager.FetchBFEPool(ctx, "BFE.pool1")
	if err != nil || got == nil {
		t.Fatalf("want pool fetched, got %v, err: %v", got, err)
	}

	missing, err := manager.FetchBFEPool(ctx, "BFE.nothing")
	if err != nil || missing != nil {
		t.Fatalf("want nil pool for missing name, got %v, err: %v", missing, err)
	}
}

func TestPoolUpdateAndFetchProductPools(t *testing.T) {
	storager := newFakePoolStorager()
	manager := icluster_conf.NewPoolManager(fakeTxn{}, storager, nil, nil)
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	one, err := manager.CreateProductPool(ctx, product, &icluster_conf.PoolParam{
		Name:      pstr("pool1"),
		Instances: demoInstances(),
	})
	if err != nil {
		t.Fatalf("CreateProductPool failed: %v", err)
	}

	updated := demoInstances()
	updated[0].Weight = 50
	if err := manager.UpdateProductPool(ctx, product, one, &icluster_conf.PoolParam{Instances: updated}); err != nil {
		t.Fatalf("UpdateProductPool failed: %v", err)
	}
	if storager.pools[one.Name].Instances[0].Weight != 50 {
		t.Fatalf("want weight 50, got %d", storager.pools[one.Name].Instances[0].Weight)
	}

	list, err := manager.FetchProductPools(ctx, product)
	if err != nil || len(list) != 1 {
		t.Fatalf("want 1 pool, got %d, err: %v", len(list), err)
	}
}
