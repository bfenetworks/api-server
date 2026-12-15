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

package certificate

import (
	"os"
	"testing"

	"github.com/bfenetworks/api-server/test/integration/testutil"
)

var sm *testutil.ServerManager
var client *testutil.Client

func TestMain(m *testing.M) {
	if !testutil.MySQLAvailable() {
		println("SKIP: local mysql not reachable, set " + testutil.EnvMySQLDSN + " to run integration tests")
		os.Exit(0)
	}
	var err error
	sm, err = testutil.StartServer()
	if err != nil {
		panic("failed to start server: " + err.Error())
	}
	client = testutil.NewClient(sm)
	code := m.Run()
	sm.Shutdown()
	os.Exit(code)
}
