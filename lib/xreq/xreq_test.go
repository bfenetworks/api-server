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

package xreq_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/lib/xreq"
	"github.com/bfenetworks/api-server/stateful"
)

type createParam struct {
	Name  string `json:"name" validate:"required,min=2"`
	Email string `json:"email" validate:"required,email"`
}

func TestBindJSONAndValidate(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"name":"demo","email":"a@b.com"}`))
	param := &createParam{}
	if err := xreq.BindJSON(req, param); err != nil {
		t.Fatalf("bind valid body failed: %v", err)
	}
	if param.Name != "demo" {
		t.Fatalf("want name demo, got %s", param.Name)
	}
}

func TestBindJSONValidationError(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/x", strings.NewReader(`{"name":"x"}`))
	param := &createParam{}
	err := xreq.BindJSON(req, param)
	if err == nil {
		t.Fatal("want validation error, got nil")
	}
	if rr := xerror.Resolve(err); rr.ErrNo != 422 {
		t.Fatalf("want ErrNo 422, got %d", rr.ErrNo)
	}
}

func TestBindForm(t *testing.T) {
	type queryParam struct {
		Version string `form:"version"`
		Limit   int    `form:"limit"`
	}
	req := httptest.NewRequest(http.MethodGet, "/x?version=v1&limit=5", nil)
	param := &queryParam{}
	if err := xreq.BindForm(req, param); err != nil {
		t.Fatalf("bind form failed: %v", err)
	}
	if param.Version != "v1" || param.Limit != 5 {
		t.Fatalf("want version=v1 limit=5, got %+v", param)
	}
}

func TestRenderSuccess(t *testing.T) {
	old := stateful.DefaultConfig
	stateful.DefaultConfig = &stateful.Config{}
	defer func() { stateful.DefaultConfig = old }()

	handler := xreq.Convert(func(req *http.Request) (interface{}, error) {
		return map[string]string{"hello": "world"}, nil
	})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	xreq.Render(rec, req, handler(req))

	if rec.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("want application/json, got %s", rec.Header().Get("Content-Type"))
	}

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body failed: %v", err)
	}
	if body["ErrNum"] != float64(200) || body["ErrMsg"] != "success" {
		t.Fatalf("want ErrNum 200 / success, got %v", body)
	}
	data, _ := body["Data"].(map[string]interface{})
	if data["hello"] != "world" {
		t.Fatalf("want Data.hello=world, got %v", body)
	}
}

func TestRenderParamError(t *testing.T) {
	old := stateful.DefaultConfig
	stateful.DefaultConfig = &stateful.Config{}
	defer func() { stateful.DefaultConfig = old }()

	handler := xreq.Convert(func(req *http.Request) (interface{}, error) {
		return nil, xerror.WrapParamErrorWithMsg("name required")
	})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	xreq.Render(rec, req, handler(req))

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body failed: %v", err)
	}
	if body["ErrNum"] != float64(422) {
		t.Fatalf("want ErrNum 422, got %v", body)
	}
	if !strings.Contains(body["ErrMsg"].(string), "name required") {
		t.Fatalf("want error message contains detail, got %v", body["ErrMsg"])
	}
}

func TestRenderNotFoundError(t *testing.T) {
	old := stateful.DefaultConfig
	stateful.DefaultConfig = &stateful.Config{}
	defer func() { stateful.DefaultConfig = old }()

	handler := xreq.Convert(func(req *http.Request) (interface{}, error) {
		return nil, xerror.WrapRecordNotExist("Product")
	})

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	rec := httptest.NewRecorder()
	xreq.Render(rec, req, handler(req))

	var body map[string]interface{}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal body failed: %v", err)
	}
	if body["ErrNum"] != float64(404) {
		t.Fatalf("want ErrNum 404, got %v", body)
	}
}

func TestResultIsSucc(t *testing.T) {
	ok := &xreq.Result{Code: 200}
	if !ok.IsSucc() {
		t.Fatal("want 200 succ")
	}
	bad := &xreq.Result{OriginErr: xerror.WrapParamErrorWithMsg("x")}
	if bad.IsSucc() {
		t.Fatal("want error result not succ")
	}
}
