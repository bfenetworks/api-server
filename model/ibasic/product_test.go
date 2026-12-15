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
	"strings"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/ibasic"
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
		ID:                f.nextID,
		Name:              *param.Name,
		Description:       derefStr(param.Description),
		MailList:          param.MailList,
		PhoneList:         param.PhoneList,
		ContactPersonList: param.ContactPersonList,
	}
	return nil
}

func (f *fakeProductStorager) UpdateProduct(ctx context.Context, old *ibasic.Product, param *ibasic.ProductParam) error {
	one, ok := f.products[old.ID]
	if !ok {
		return xerror.WrapRecordNotExist("Product")
	}
	if param.Description != nil {
		one.Description = *param.Description
	}
	if param.MailList != nil {
		one.MailList = param.MailList
	}
	if param.PhoneList != nil {
		one.PhoneList = param.PhoneList
	}
	if param.ContactPersonList != nil {
		one.ContactPersonList = param.ContactPersonList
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

func newProductManager() (*ibasic.ProductManager, *fakeProductStorager) {
	fs := newFakeProductStorager()
	return ibasic.NewProductManager(fakeTxn{}, fs), fs
}

func TestProductLifecycle(t *testing.T) {
	manager, storager := newProductManager()
	ctx := context.Background()

	param := &ibasic.ProductParam{
		Name:              pstr("product-demo"),
		Description:       pstr("demo"),
		MailList:          []string{"op@bfenetwork.com"},
		PhoneList:         []string{"13512341234"},
		ContactPersonList: []string{"manager@bfenetwork.com"},
	}
	if err := manager.CreateProduct(ctx, param); err != nil {
		t.Fatalf("CreateProduct failed: %v", err)
	}

	list, err := manager.FetchProducts(ctx, &ibasic.ProductFilter{Name: pstr("product-demo")})
	if err != nil {
		t.Fatalf("FetchProducts failed: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("want 1 product, got %d", len(list))
	}
	if list[0].Description != "demo" {
		t.Fatalf("want description demo, got %s", list[0].Description)
	}

	// update full fields
	if err := manager.UpdateProduct(ctx, list[0], &ibasic.ProductParam{
		Description: pstr("demo2"),
		MailList:    []string{"op2@bfenetwork.com"},
	}); err != nil {
		t.Fatalf("UpdateProduct failed: %v", err)
	}

	// delete
	if err := manager.DeleteProduct(ctx, list[0]); err != nil {
		t.Fatalf("DeleteProduct failed: %v", err)
	}
	if len(storager.products) != 0 {
		t.Fatalf("want empty storager, got %d", len(storager.products))
	}
}

func TestProductCreateDuplicate(t *testing.T) {
	manager, _ := newProductManager()
	ctx := context.Background()

	if err := manager.CreateProduct(ctx, &ibasic.ProductParam{Name: pstr("dup")}); err != nil {
		t.Fatalf("first CreateProduct failed: %v", err)
	}

	err := manager.CreateProduct(ctx, &ibasic.ProductParam{Name: pstr("dup")})
	if err == nil {
		t.Fatal("want duplicate create error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 555 {
		t.Fatalf("want ErrNo 555, got %d (%s)", rr.ErrNo, rr.Type)
	}
}

func TestProductBuildinProtected(t *testing.T) {
	manager, _ := newProductManager()
	ctx := context.Background()

	buildin := &ibasic.Product{ID: 1, Name: "BFE"}
	if err := manager.DeleteProduct(ctx, buildin); err == nil {
		t.Fatal("want error when deleting build-in product, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 500 {
		t.Fatalf("want ErrNo 500, got %d", rr.ErrNo)
	}

	if err := manager.UpdateProduct(ctx, buildin, &ibasic.ProductParam{Description: pstr("x")}); err == nil {
		t.Fatal("want error when updating build-in product, got nil")
	}
}

func TestProductFetchFilterNeID(t *testing.T) {
	manager, _ := newProductManager()
	ctx := context.Background()

	for _, name := range []string{"p1", "p2"} {
		if err := manager.CreateProduct(ctx, &ibasic.ProductParam{Name: pstr(name)}); err != nil {
			t.Fatalf("CreateProduct failed: %v", err)
		}
	}

	all, err := manager.FetchProducts(ctx, nil)
	if err != nil || len(all) != 2 {
		t.Fatalf("want 2 products, got %d, err: %v", len(all), err)
	}

	excluded, err := manager.FetchProducts(ctx, &ibasic.ProductFilter{NeID: int64Ptr(1)})
	if err != nil || len(excluded) != 2 {
		t.Fatalf("NeID filter should not exclude other ids, got %d, err: %v", len(excluded), err)
	}
}

func int64Ptr(i int64) *int64 { return &i }

func TestErrMsgContainsType(t *testing.T) {
	err := xerror.WrapRecordExisted("Product")
	msg := err.Error()
	if !strings.Contains(msg, "Product") {
		t.Fatalf("want error message contains Product, got %s", msg)
	}
}
