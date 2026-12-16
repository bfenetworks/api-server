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

package icluster_conf_test

import (
	"context"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/model/icluster_conf"
)

type fakeSubClusterStorager struct {
	subClusters map[int64]*icluster_conf.SubCluster
	nextID      int64
}

func newFakeSubClusterStorager() *fakeSubClusterStorager {
	return &fakeSubClusterStorager{subClusters: map[int64]*icluster_conf.SubCluster{}, nextID: 100}
}

func (f *fakeSubClusterStorager) FetchSubClusterList(ctx context.Context, param *icluster_conf.SubClusterFilter) ([]*icluster_conf.SubCluster, error) {
	rst := []*icluster_conf.SubCluster{}
	for _, one := range f.subClusters {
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

func (f *fakeSubClusterStorager) CreateSubCluster(ctx context.Context, param *icluster_conf.SubClusterParam) error {
	f.nextID++
	f.subClusters[f.nextID] = &icluster_conf.SubCluster{
		ID:           f.nextID,
		Name:         *param.Name,
		ClusterID:    param.Cluster.ID,
		ProductID:    param.Product.ID,
		ProductName:  param.Product.Name,
		InstancePool: param.InstancePool,
		Description:  derefStr(param.Description),
	}
	return nil
}

func (f *fakeSubClusterStorager) DeleteSubCluster(ctx context.Context, param *icluster_conf.SubCluster) error {
	delete(f.subClusters, param.ID)
	return nil
}

func (f *fakeSubClusterStorager) UpdateSubCluster(ctx context.Context, one *icluster_conf.SubCluster, param *icluster_conf.SubClusterParam) error {
	sc, ok := f.subClusters[one.ID]
	if !ok {
		return xerror.WrapRecordNotExist("SubCluster")
	}
	if param.Description != nil {
		sc.Description = *param.Description
	}
	return nil
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func newSubClusterManager() (*icluster_conf.SubClusterManager, *fakeSubClusterStorager) {
	fs := newFakeSubClusterStorager()
	poolStorager := newFakePoolStorager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	if _, err := poolStorager.CreatePool(context.Background(), product, &icluster_conf.PoolParam{
		Name:      pstr("product1.pool1"),
		Instances: demoInstances(),
	}); err != nil {
		panic(err)
	}

	manager := icluster_conf.NewSubClusterManager(fakeTxn{}, fs, nil, poolStorager, nil)
	return manager, fs
}

func TestSubClusterLifecycle(t *testing.T) {
	manager, storager := newSubClusterManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateSubCluster(ctx, product, &icluster_conf.SubClusterParam{
		Name:        pstr("sub1"),
		PoolName:    pstr("product1.pool1"),
		Description: pstr("desc"),
	}); err != nil {
		t.Fatalf("CreateSubCluster failed: %v", err)
	}

	list, err := manager.SubClusterList(ctx, &icluster_conf.SubClusterFilter{Product: product})
	if err != nil || len(list) != 1 {
		t.Fatalf("want 1 sub cluster, got %d, err: %v", len(list), err)
	}
	if list[0].InstancePool == nil || list[0].InstancePool.Name != "product1.pool1" {
		t.Fatalf("want instance pool attached, got %+v", list[0].InstancePool)
	}
	if list[0].ClusterID != -1 {
		t.Fatalf("want unbinding marker -1, got %d", list[0].ClusterID)
	}

	// update description
	if err := manager.UpdateSubCluster(ctx, list[0], &icluster_conf.SubClusterParam{Description: pstr("desc2")}); err != nil {
		t.Fatalf("UpdateSubCluster failed: %v", err)
	}

	// delete
	if err := manager.DeleteSubCluster(ctx, list[0]); err != nil {
		t.Fatalf("DeleteSubCluster failed: %v", err)
	}
	if len(storager.subClusters) != 0 {
		t.Fatalf("want empty storager, got %d", len(storager.subClusters))
	}
}

func TestSubClusterCreateDuplicate(t *testing.T) {
	manager, _ := newSubClusterManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	param := &icluster_conf.SubClusterParam{Name: pstr("dup"), PoolName: pstr("product1.pool1")}
	if err := manager.CreateSubCluster(ctx, product, param); err != nil {
		t.Fatalf("CreateSubCluster failed: %v", err)
	}
	err := manager.CreateSubCluster(ctx, product, param)
	if err == nil {
		t.Fatal("want duplicate error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 555 {
		t.Fatalf("want ErrNo 555, got %d", rr.ErrNo)
	}
}

func TestSubClusterCreatePoolNotExist(t *testing.T) {
	manager, _ := newSubClusterManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	err := manager.CreateSubCluster(ctx, product, &icluster_conf.SubClusterParam{
		Name:     pstr("sub2"),
		PoolName: pstr("product1.nothing"),
	})
	if err == nil {
		t.Fatal("want pool not exist error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 422 {
		t.Fatalf("want ErrNo 422, got %d", rr.ErrNo)
	}
}

func TestSubClusterDeleteMountedRejected(t *testing.T) {
	manager, _ := newSubClusterManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateSubCluster(ctx, product, &icluster_conf.SubClusterParam{
		Name:     pstr("sub3"),
		PoolName: pstr("product1.pool1"),
	}); err != nil {
		t.Fatalf("CreateSubCluster failed: %v", err)
	}
	list, _ := manager.SubClusterList(ctx, &icluster_conf.SubClusterFilter{Product: product})
	list[0].ClusterID = 5 // simulate mounted to a cluster

	if err := manager.DeleteSubCluster(ctx, list[0]); err == nil {
		t.Fatal("want mounted delete error, got nil")
	}
}

func TestSubClusterFetchByNameAndID(t *testing.T) {
	manager, _ := newSubClusterManager()
	product := &ibasic.Product{ID: 10, Name: "product1"}
	ctx := context.Background()

	if err := manager.CreateSubCluster(ctx, product, &icluster_conf.SubClusterParam{
		Name:     pstr("sub-fetch"),
		PoolName: pstr("product1.pool1"),
	}); err != nil {
		t.Fatalf("CreateSubCluster failed: %v", err)
	}

	byName, err := manager.FetchSubCluster(ctx, &icluster_conf.SubClusterFilter{
		Names:   []string{"sub-fetch"},
		Product: product,
	})
	if err != nil || byName == nil {
		t.Fatalf("want sub cluster by name, got %v, err: %v", byName, err)
	}

	byID, err := manager.FetchSubCluster(ctx, &icluster_conf.SubClusterFilter{ID: &byName.ID})
	if err != nil || byID == nil {
		t.Fatalf("want sub cluster by id, got %v, err: %v", byID, err)
	}
}
