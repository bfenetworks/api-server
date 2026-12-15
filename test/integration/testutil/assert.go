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
	"encoding/json"
	"testing"
)

// AssertSuccess verifies ErrNum == 200.
func AssertSuccess(t *testing.T, resp APIResponse) {
	t.Helper()
	if resp.ErrNum != 200 {
		t.Fatalf("want ErrNum 200, got %s", resp)
	}
}

// AssertErrCode verifies ErrNum equals the expected code.
func AssertErrCode(t *testing.T, resp APIResponse, code int) {
	t.Helper()
	if resp.ErrNum != code {
		t.Fatalf("want ErrNum %d, got %s", code, resp)
	}
}

// AssertDataNotEmpty verifies Data is present and not null/empty.
func AssertDataNotEmpty(t *testing.T, resp APIResponse) {
	t.Helper()
	if len(resp.Data) == 0 || string(resp.Data) == "null" {
		t.Fatalf("want non-empty Data, got %s", resp)
	}
}

// AssertDataFieldEquals verifies Data[field] equals expected.
func AssertDataFieldEquals(t *testing.T, resp APIResponse, field string, expected interface{}) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal Data failed: %v, raw: %s", err, resp.Data)
	}
	if data[field] != expected {
		t.Fatalf("want Data.%s = %v, got %v (raw %s)", field, expected, data[field], resp.Data)
	}
}

// AssertDataFieldNotEmpty verifies Data[field] exists and is not empty string.
func AssertDataFieldNotEmpty(t *testing.T, resp APIResponse, field string) {
	t.Helper()
	var data map[string]interface{}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal Data failed: %v, raw: %s", err, resp.Data)
	}
	if data[field] == nil || data[field] == "" {
		t.Fatalf("want Data.%s non-empty, got %s", field, resp.Data)
	}
}

// AssertListLen verifies Data is a list of the expected length.
func AssertListLen(t *testing.T, resp APIResponse, length int) {
	t.Helper()
	var list []interface{}
	if err := json.Unmarshal(resp.Data, &list); err != nil {
		t.Fatalf("unmarshal Data as list failed: %v, raw: %s", err, resp.Data)
	}
	if len(list) != length {
		t.Fatalf("want list length %d, got %d (raw %s)", length, len(list), resp.Data)
	}
}
