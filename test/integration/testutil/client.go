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

package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

// APIResponse is the unified response envelope of api-server.
type APIResponse struct {
	ErrNum int             `json:"ErrNum"`
	ErrMsg string          `json:"ErrMsg"`
	Data   json.RawMessage `json:"Data"`
}

// Client is a thin HTTP client bound to a test server.
type Client struct {
	BaseURL string
}

// NewClient returns a client for the given server manager.
func NewClient(sm *ServerManager) *Client {
	return &Client{BaseURL: sm.BaseURL}
}

func (c *Client) do(t *testing.T, method, path string, body interface{}) APIResponse {
	t.Helper()
	var reader io.Reader
	if body != nil {
		bs, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body failed: %v", err)
		}
		reader = bytes.NewReader(bs)
	}

	req, err := http.NewRequest(method, c.BaseURL+path, reader)
	if err != nil {
		t.Fatalf("new request failed: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer resp.Body.Close()

	var ar APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&ar); err != nil {
		t.Fatalf("decode response of %s %s failed: %v", method, path, err)
	}
	return ar
}

func (c *Client) Get(t *testing.T, path string) APIResponse {
	return c.do(t, http.MethodGet, path, nil)
}

func (c *Client) Post(t *testing.T, path string, body interface{}) APIResponse {
	return c.do(t, http.MethodPost, path, body)
}

func (c *Client) Patch(t *testing.T, path string, body interface{}) APIResponse {
	return c.do(t, http.MethodPatch, path, body)
}

func (c *Client) Delete(t *testing.T, path string) APIResponse {
	return c.do(t, http.MethodDelete, path, nil)
}

// GetRaw performs a GET and returns status, content type and raw body.
func (c *Client) GetRaw(t *testing.T, path string) (int, string, []byte) {
	t.Helper()
	resp, err := http.Get(c.BaseURL + path)
	if err != nil {
		t.Fatalf("GET %s failed: %v", path, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body of %s failed: %v", path, err)
	}
	return resp.StatusCode, resp.Header.Get("Content-Type"), body
}

func (ar APIResponse) String() string {
	return fmt.Sprintf("{ErrNum:%d ErrMsg:%q Data:%s}", ar.ErrNum, ar.ErrMsg, ar.Data)
}
