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

package iauth_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/model/ibasic"
	"github.com/bfenetworks/api-server/stateful"
)

type fakeTxn struct{}

func (fakeTxn) AtomExecute(ctx context.Context, do func(context.Context) error) error {
	return do(ctx)
}

func TestMain(m *testing.M) {
	stateful.DefaultConfig = &stateful.Config{
		RunTime: stateful.RunTimeConfig{SessionExpireInDay: 10},
	}
	os.Exit(m.Run())
}

func pstr(s string) *string { return &s }

type fakeAuthenticateStorager struct {
	users  map[int64]*iauth.User
	tokens map[int64]*iauth.Token
	nextID int64
}

func newFakeAuthenticateStorager() *fakeAuthenticateStorager {
	return &fakeAuthenticateStorager{
		users:  map[int64]*iauth.User{},
		tokens: map[int64]*iauth.Token{},
		nextID: 100,
	}
}

func contains(list []string, s string) bool {
	for _, one := range list {
		if one == s {
			return true
		}
	}
	return false
}

func (f *fakeAuthenticateStorager) FetchUser(ctx context.Context, param *iauth.UserFilter) (*iauth.User, error) {
	for _, one := range f.users {
		if param.Name != nil && *param.Name != one.Name {
			continue
		}
		if param.Type != nil && *param.Type != one.Type {
			continue
		}
		if param.SessionKey != nil && *param.SessionKey != one.SessionKey {
			continue
		}
		return one, nil
	}
	return nil, nil
}

func (f *fakeAuthenticateStorager) FetchUserList(ctx context.Context, param *iauth.UserFilter) ([]*iauth.User, error) {
	rst := []*iauth.User{}
	for _, one := range f.users {
		if param != nil && param.Type != nil && *param.Type != one.Type {
			continue
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeAuthenticateStorager) CreateUser(ctx context.Context, param *iauth.UserParam) error {
	f.nextID++
	f.users[f.nextID] = &iauth.User{
		ID:                 f.nextID,
		Name:               *param.Name,
		Type:               iauth.UserTypeNormal,
		Password:           derefStr(param.Password),
		Admin:              contains(param.Scopes, iauth.ScopeSystem),
		SessionKeyCreateAt: time.Now(),
	}
	return nil
}

func (f *fakeAuthenticateStorager) UpdateUser(ctx context.Context, user *iauth.User, param *iauth.UserParam) error {
	one, ok := f.users[user.ID]
	if !ok {
		return xerror.WrapRecordNotExist("User")
	}
	if param.Password != nil {
		one.Password = *param.Password
	}
	if param.SessionKey != nil {
		one.SessionKey = *param.SessionKey
	}
	if param.SessionKeyCreateAt != nil {
		one.SessionKeyCreateAt = *param.SessionKeyCreateAt
	}
	return nil
}

func (f *fakeAuthenticateStorager) DeleteUser(ctx context.Context, user *iauth.User) error {
	delete(f.users, user.ID)
	return nil
}

func (f *fakeAuthenticateStorager) FetchTokens(ctx context.Context, param *iauth.TokenFilter) ([]*iauth.Token, error) {
	rst := []*iauth.Token{}
	for _, one := range f.tokens {
		if param != nil {
			if param.Name != nil && *param.Name != one.Name {
				continue
			}
			if param.Token != nil && *param.Token != one.Token {
				continue
			}
		}
		rst = append(rst, one)
	}
	return rst, nil
}

func (f *fakeAuthenticateStorager) CreateToken(ctx context.Context, param *iauth.TokenParam) error {
	f.nextID++
	f.tokens[f.nextID] = &iauth.Token{
		ID:    f.nextID,
		Name:  *param.Name,
		Token: derefStr(param.Token),
		Scope: derefStr(param.Scope),
	}
	return nil
}

func (f *fakeAuthenticateStorager) DeleteToken(ctx context.Context, param *iauth.Token) error {
	delete(f.tokens, param.ID)
	return nil
}

type fakeAuthorizeStorager struct {
	userProducts  map[int64][]int64
	tokenProducts map[int64][]int64
}

func newFakeAuthorizeStorager() *fakeAuthorizeStorager {
	return &fakeAuthorizeStorager{
		userProducts:  map[int64][]int64{},
		tokenProducts: map[int64][]int64{},
	}
}

func (f *fakeAuthorizeStorager) UnbindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	kept := []int64{}
	for _, pid := range f.userProducts[user.ID] {
		if pid != product.ID {
			kept = append(kept, pid)
		}
	}
	f.userProducts[user.ID] = kept
	return nil
}
func (f *fakeAuthorizeStorager) UnbindUserAllProduct(ctx context.Context, user *iauth.User) error {
	delete(f.userProducts, user.ID)
	return nil
}
func (f *fakeAuthorizeStorager) BindUserProduct(ctx context.Context, user *iauth.User, product *ibasic.Product) error {
	f.userProducts[user.ID] = append(f.userProducts[user.ID], product.ID)
	return nil
}
func (f *fakeAuthorizeStorager) FetchUserProducts(ctx context.Context, user *iauth.User) ([]*ibasic.Product, error) {
	rst := []*ibasic.Product{}
	for _, pid := range f.userProducts[user.ID] {
		rst = append(rst, &ibasic.Product{ID: pid})
	}
	return rst, nil
}
func (f *fakeAuthorizeStorager) FetchProductUsers(ctx context.Context, product *ibasic.Product) ([]*iauth.User, error) {
	return nil, nil
}
func (f *fakeAuthorizeStorager) UpdateUserScopes(ctx context.Context, user *iauth.User, scopes []string) error {
	return nil
}
func (f *fakeAuthorizeStorager) IsUserProductGranted(ctx context.Context, user *iauth.User, product *ibasic.Product) (bool, error) {
	for _, pid := range f.userProducts[user.ID] {
		if pid == product.ID {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeAuthorizeStorager) UnbindTokenAllProduct(ctx context.Context, token *iauth.Token) error {
	delete(f.tokenProducts, token.ID)
	return nil
}
func (f *fakeAuthorizeStorager) BindTokenProduct(ctx context.Context, token *iauth.Token, product *ibasic.Product) error {
	f.tokenProducts[token.ID] = append(f.tokenProducts[token.ID], product.ID)
	return nil
}
func (f *fakeAuthorizeStorager) FetchProductTokens(ctx context.Context, product *ibasic.Product) ([]*iauth.Token, error) {
	return nil, nil
}
func (f *fakeAuthorizeStorager) IsTokenProductGranted(ctx context.Context, token *iauth.Token, product *ibasic.Product) (bool, error) {
	for _, pid := range f.tokenProducts[token.ID] {
		if pid == product.ID {
			return true, nil
		}
	}
	return false, nil
}
func (f *fakeAuthorizeStorager) FetchTokenProduct(ctx context.Context, token *iauth.Token) (*ibasic.Product, error) {
	for _, pid := range f.tokenProducts[token.ID] {
		return &ibasic.Product{ID: pid}, nil
	}
	return nil, nil
}
func (f *fakeAuthorizeStorager) BatchFetchTokenProduct(ctx context.Context, tokens []*iauth.Token) (map[int64]*ibasic.Product, error) {
	rst := map[int64]*ibasic.Product{}
	for _, token := range tokens {
		if p, err := f.FetchTokenProduct(ctx, token); err == nil && p != nil {
			rst[token.ID] = p
		}
	}
	return rst, nil
}

type managers struct {
	auth     *iauth.AuthenticateManager
	authz    *iauth.AuthorizeManager
	storager *fakeAuthenticateStorager
	authzSt  *fakeAuthorizeStorager
}

func newManagers() *managers {
	fs := newFakeAuthenticateStorager()
	as := newFakeAuthorizeStorager()
	return &managers{
		auth:     iauth.NewAuthenticateManager(fakeTxn{}, fs, as),
		authz:    iauth.NewAuthorizeManager(fakeTxn{}, as),
		storager: fs,
		authzSt:  as,
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func TestUserLifecycleAndSessionKey(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	if err := m.auth.CreateUser(ctx, &iauth.UserParam{
		Name:     pstr("user_demo"),
		Password: pstr("password123"),
		Scopes:   []string{iauth.ScopeProduct},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// duplicate
	if err := m.auth.CreateUser(ctx, &iauth.UserParam{Name: pstr("user_demo"), Password: pstr("password123")}); err == nil {
		t.Fatal("want duplicate user error, got nil")
	}

	// authenticate by password, session key issued
	v, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypePassword,
		Identify: "user_demo",
		Extend:   "password123",
	})
	if err != nil {
		t.Fatalf("Authenticate by password failed: %v", err)
	}
	if v.User.SessionKey == "" {
		t.Fatal("want session key issued after password auth")
	}

	// authenticate by session key
	v2, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypeSessionKey,
		Identify: v.User.SessionKey,
	})
	if err != nil {
		t.Fatalf("Authenticate by session key failed: %v", err)
	}
	if v2.User.Name != "user_demo" {
		t.Fatalf("want user_demo, got %s", v2.User.Name)
	}

	// destroy session key
	if err := m.auth.DestroySessionKey(ctx, v.User.SessionKey); err != nil {
		t.Fatalf("DestroySessionKey failed: %v", err)
	}
	if _, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypeSessionKey,
		Identify: v.User.SessionKey,
	}); err == nil {
		t.Fatal("want auth fail after session key destroyed")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 401 {
		t.Fatalf("want ErrNo 401, got %d", rr.ErrNo)
	}
}

func TestAuthenticateFailures(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	if err := m.auth.CreateUser(ctx, &iauth.UserParam{
		Name:     pstr("u1"),
		Password: pstr("password123"),
		Scopes:   []string{iauth.ScopeProduct},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// wrong password
	if _, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypePassword,
		Identify: "u1",
		Extend:   "wrong",
	}); err == nil {
		t.Fatal("want wrong password error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 401 {
		t.Fatalf("want ErrNo 401, got %d", rr.ErrNo)
	}

	// user not exist
	if _, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypePassword,
		Identify: "nobody",
		Extend:   "password123",
	}); err == nil {
		t.Fatal("want user not exist error, got nil")
	}

	// illegal auth type
	if _, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{Type: "Nonsense", Identify: "x"}); err == nil {
		t.Fatal("want illegal auth type error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 422 {
		t.Fatalf("want ErrNo 422, got %d", rr.ErrNo)
	}
}

func TestUpdateUserPassword(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	if err := m.auth.CreateUser(ctx, &iauth.UserParam{
		Name:     pstr("u2"),
		Password: pstr("password123"),
		Scopes:   []string{iauth.ScopeProduct},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	// wrong old password rejected
	if err := m.auth.UpdateUserPassword(ctx, &iauth.PasswordChangeData{
		UserName:    "u2",
		OldPassword: "wrong",
		Password:    "newpassword1",
	}); err == nil {
		t.Fatal("want invalid old password error, got nil")
	}

	// correct old password
	if err := m.auth.UpdateUserPassword(ctx, &iauth.PasswordChangeData{
		UserName:    "u2",
		OldPassword: "password123",
		Password:    "newpassword1",
	}); err != nil {
		t.Fatalf("UpdateUserPassword failed: %v", err)
	}

	// too short password rejected
	if err := m.auth.UpdateUserPassword(ctx, &iauth.PasswordChangeData{
		UserName: "u2",
		Password: "123",
	}); err == nil {
		t.Fatal("want short password error, got nil")
	}
}

func TestTokenLifecycle(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	product := &ibasic.Product{ID: 1, Name: "product_demo"}
	token, err := m.auth.CreateToken(ctx, &iauth.TokenParam{
		Name:  pstr("token_demo"),
		Scope: pstr(iauth.ScopeProduct),
	}, product)
	if err != nil {
		t.Fatalf("CreateToken failed: %v", err)
	}
	if token.Token == "" {
		t.Fatal("want non-empty token value")
	}
	if len(m.authzSt.tokenProducts[token.ID]) != 1 || m.authzSt.tokenProducts[token.ID][0] != 1 {
		t.Fatal("want token bound to product")
	}

	// duplicate name rejected
	if _, err := m.auth.CreateToken(ctx, &iauth.TokenParam{
		Name:  pstr("token_demo"),
		Scope: pstr(iauth.ScopeProduct),
	}, product); err == nil {
		t.Fatal("want duplicate token error, got nil")
	}

	// authenticate by token
	v, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypeToken,
		Identify: token.Token,
	})
	if err != nil {
		t.Fatalf("Authenticate by token failed: %v", err)
	}
	if v.Token.Name != "token_demo" {
		t.Fatalf("want token_demo, got %s", v.Token.Name)
	}

	// token scope product authorization
	granted, err := m.authzSt.IsTokenProductGranted(ctx, v.Token, product)
	if err != nil || !granted {
		t.Fatalf("want token product granted, got %v, err: %v", granted, err)
	}

	// delete token
	if err := m.auth.DeleteToken(ctx, token); err != nil {
		t.Fatalf("DeleteToken failed: %v", err)
	}
	if _, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypeToken,
		Identify: token.Token,
	}); err == nil {
		t.Fatal("want auth fail after token deleted")
	}
}

func TestDeleteUserNotExist(t *testing.T) {
	m := newManagers()
	if err := m.auth.DeleteUser(context.Background(), "nobody"); err == nil {
		t.Fatal("want record not exist error, got nil")
	} else if rr := xerror.Resolve(err); rr.ErrNo != 404 {
		t.Fatalf("want ErrNo 404, got %d", rr.ErrNo)
	}
}

func TestAdminScopeIsSystem(t *testing.T) {
	m := newManagers()
	ctx := context.Background()

	if err := m.auth.CreateUser(ctx, &iauth.UserParam{
		Name:     pstr("admin1"),
		Password: pstr("password123"),
		Scopes:   []string{iauth.ScopeSystem},
	}); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	v, err := m.auth.Authenticate(ctx, &iauth.AuthenticateParam{
		Type:     iauth.AuthTypePassword,
		Identify: "admin1",
		Extend:   "password123",
	})
	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}
	if !v.IsAdmin() {
		t.Fatal("want admin visitor")
	}
	if got := v.GetScopes(); len(got) != 1 || got[0] != iauth.ScopeSystem {
		t.Fatalf("want System scope, got %v", got)
	}
}
