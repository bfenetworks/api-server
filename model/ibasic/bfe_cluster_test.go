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

package ibasic_test

import (
	"context"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
)

type fakeBFEClusterStorager struct {
	clusters map[int64]*ibasic.BFECluster
	nextID   int64
}

func newFakeBFEClusterStorager() *fakeBFEClusterStorager {
	return &fakeBFEClusterStorager{clusters: map[int64]*ibasic.BFECluster{}, nextID: 100}
}

func (f *fakeBFEClusterStorager) FetchBFEClusters(ctx context.Context, param *ibasic.BFEClusterFilter) ([]*ibasic.BFECluster, error) {
	rst := []*ibasic.BFECluster{}
	for _, one := range f.clusters {
		if param != nil && param.Name != nil && *param.Name != one.Name {
			continue
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeBFEClusterStorager) CreateBFECluster(ctx context.Context, param *ibasic.BFEClusterParam) error {
	f.nextID++
	f.clusters[f.nextID] = &ibasic.BFECluster{
		ID:   f.nextID,
		Name: *param.Name,
		Pool: derefStr(param.Pool),
	}
	return nil
}

func (f *fakeBFEClusterStorager) DeleteBFECluster(ctx context.Context, param *ibasic.BFECluster) error {
	delete(f.clusters, param.ID)
	return nil
}

func newBFEClusterManager() *ibasic.BFEClusterManager {
	return ibasic.NewBFEClusterManager(fakeTxn{}, newFakeBFEClusterStorager())
}

func TestBFEClusterLifecycle(t *testing.T) {
	manager := newBFEClusterManager()
	ctx := context.Background()

	if err := manager.CreateBFECluster(ctx, &ibasic.BFEClusterParam{
		Name: pstr("bfe-cluster1.sk"),
		Pool: pstr("BFE.pool1"),
	}); err != nil {
		t.Fatalf("CreateBFECluster failed: %v", err)
	}

	list, err := manager.FetchBFEClusters(ctx, nil)
	if err != nil || len(list) != 1 {
		t.Fatalf("want 1 cluster, got %d, err: %v", len(list), err)
	}
	if list[0].Pool != "BFE.pool1" {
		t.Fatalf("want pool BFE.pool1, got %s", list[0].Pool)
	}

	if err := manager.DeleteBFECluster(ctx, &ibasic.BFEClusterParam{Name: pstr("bfe-cluster1.sk")}); err != nil {
		t.Fatalf("DeleteBFECluster failed: %v", err)
	}
	list, err = manager.FetchBFEClusters(ctx, nil)
	if err != nil || len(list) != 0 {
		t.Fatalf("want 0 cluster after delete, got %d, err: %v", len(list), err)
	}
}

func TestBFEClusterCreateDuplicate(t *testing.T) {
	manager := newBFEClusterManager()
	ctx := context.Background()

	if err := manager.CreateBFECluster(ctx, &ibasic.BFEClusterParam{Name: pstr("dup"), Pool: pstr("BFE.x")}); err != nil {
		t.Fatalf("first CreateBFECluster failed: %v", err)
	}

	err := manager.CreateBFECluster(ctx, &ibasic.BFEClusterParam{Name: pstr("dup"), Pool: pstr("BFE.x")})
	if err == nil {
		t.Fatal("want duplicate create error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 555 {
		t.Fatalf("want ErrNo 555, got %d", rr.ErrNo)
	}
}
