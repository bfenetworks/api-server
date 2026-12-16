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

package iauth_test

import (
	"context"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/model/ibasic"
)

func TestAuthorizateAdminPass(t *testing.T) {
	m := newManagers()
	ctx := iauth.NewVisitorContext(context.Background(), &iauth.Visitor{
		User: &iauth.User{Name: "admin", Admin: true},
	})

	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureProduct, iauth.ActionCreate)); err != nil {
		t.Fatalf("want admin pass, got %v", err)
	}
	if err := m.authz.Authorizate(ctx, iauth.FAP(iauth.FeatureRoute, iauth.ActionUpdate)); err != nil {
		t.Fatalf("want admin pass with product validation, got %v", err)
	}
}

func TestAuthorizateScopeGrantAndDeny(t *testing.T) {
	m := newManagers()

	// Product scope user: CRUD granted on product resources, user management denied
	ctx := iauth.NewVisitorContext(context.Background(), &iauth.Visitor{
		User: &iauth.User{Name: "normal", Admin: false},
	})
	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureProduct, iauth.ActionCreate)); err != nil {
		t.Fatalf("want product create granted, got %v", err)
	}
	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureUser, iauth.ActionCreate)); err == nil {
		t.Fatal("want user create denied, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 402 {
		t.Fatalf("want ErrNo 402, got %d", rr.ErrNo)
	}

	// Support scope token: export allowed, read denied
	ctx = iauth.NewVisitorContext(context.Background(), &iauth.Visitor{
		Token: &iauth.Token{Name: "t", Scope: iauth.ScopeSupport},
	})
	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureRoute, iauth.ActionExport)); err != nil {
		t.Fatalf("want route export granted, got %v", err)
	}
	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureRoute, iauth.ActionReadAll)); err == nil {
		t.Fatal("want route read denied for support token, got nil")
	}

	// Unknown scope: everything denied
	ctx = iauth.NewVisitorContext(context.Background(), &iauth.Visitor{
		Token: &iauth.Token{Name: "t", Scope: "Nonsense"},
	})
	if err := m.authz.Authorizate(ctx, iauth.FA(iauth.FeatureRoute, iauth.ActionExport)); err == nil {
		t.Fatal("want unknown scope denied, got nil")
	}
}

func TestAuthorizateProductValidation(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	if err := m.auth.CreateUser(ctx, &iauth.UserParam{
		Name:     pstr("u1"),
		Password: pstr("password123"),
		Scopes:   []string{iauth.ScopeProduct},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	user, err := m.storager.FetchUser(ctx, &iauth.UserFilter{Name: pstr("u1")})
	if err != nil {
		t.Fatalf("FetchUser failed: %v", err)
	}

	product := &ibasic.Product{ID: 1, Name: "p1"}
	visitorCtx := ibasic.NewProductContext(iauth.NewVisitorContext(ctx, &iauth.Visitor{User: user}), product)

	// not granted: Feature pass but product deny
	err = m.authz.Authorizate(visitorCtx, iauth.FAP(iauth.FeatureDomain, iauth.ActionCreate))
	if err == nil {
		t.Fatal("want product deny, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 402 {
		t.Fatalf("want ErrNo 402, got %d", rr.ErrNo)
	}

	// grant then pass
	if err := m.authz.BindUserProduct(ctx, user, product); err != nil {
		t.Fatalf("BindUserProduct failed: %v", err)
	}
	if err := m.authz.Authorizate(visitorCtx, iauth.FAP(iauth.FeatureDomain, iauth.ActionCreate)); err != nil {
		t.Fatalf("want pass after grant, got %v", err)
	}

	// unbind then deny again
	if err := m.authz.UnBindUserProduct(ctx, user, product); err != nil {
		t.Fatalf("UnBindUserProduct failed: %v", err)
	}
	if err := m.authz.Authorizate(visitorCtx, iauth.FAP(iauth.FeatureDomain, iauth.ActionCreate)); err == nil {
		t.Fatal("want deny after unbind, got nil")
	}
}

func TestAuthorizateNotLogin(t *testing.T) {
	m := newManagers()
	if err := m.authz.Authorizate(context.Background(), iauth.FA(iauth.FeatureProduct, iauth.ActionRead)); err == nil {
		t.Fatal("want not login error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 401 {
		t.Fatalf("want ErrNo 401, got %d", rr.ErrNo)
	}
}
