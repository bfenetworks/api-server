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

// Package testutil provides server lifecycle, HTTP client, assertion and
// fixture helpers for api-server integration tests.
package testutil

import (
	"database/sql"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// ServerManager holds a running api-server test instance backed by a
// per-test MySQL database.
type ServerManager struct {
	BaseURL string
	DBName  string

	cmd      *exec.Cmd
	adminDSN string
	workDir  string
	db       *sql.DB
}

const (
	// EnvMySQLDSN is the admin DSN (without database name) used to create
	// per-test databases, e.g. "root:pass@tcp(127.0.0.1:3306)/".
	EnvMySQLDSN = "APISERVER_MYSQL_DSN"
)

// RepoRoot returns the absolute path of the api-server repository root
// (three levels up from this source file: testutil -> integration -> test -> root).
func RepoRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		panic("cannot resolve source file path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func adminDSN() string {
	if dsn := os.Getenv(EnvMySQLDSN); dsn != "" {
		return dsn
	}
	return "root@tcp(127.0.0.1:3306)/"
}

// MySQLAvailable reports whether the configured admin DSN is reachable.
func MySQLAvailable() bool {
	db, err := sql.Open("mysql", adminDSN())
	if err != nil {
		return false
	}
	defer db.Close()
	return db.Ping() == nil
}

func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// StartServer compiles the api-server binary, creates a fresh MySQL database
// (api_server_it_*), initializes it with db_ddl.sql, and starts the server
// with SkipTokenValidate enabled.
func StartServer() (*ServerManager, error) {
	dsn := adminDSN()
	adminDB, err := sql.Open("mysql", dsn+"?multiStatements=true")
	if err != nil {
		return nil, fmt.Errorf("open admin mysql failed: %v", err)
	}
	if err := adminDB.Ping(); err != nil {
		adminDB.Close()
		return nil, fmt.Errorf("local mysql not reachable (%s): %v", dsn, err)
	}

	sm := &ServerManager{adminDSN: dsn, db: adminDB}
	sm.DBName = "api_server_it_" + strings.ToLower(RandomString(8))
	if _, err := adminDB.Exec("CREATE DATABASE " + sm.DBName); err != nil {
		sm.cleanupDB()
		return nil, fmt.Errorf("create database failed: %v", err)
	}
	if err := sm.initSchema(); err != nil {
		sm.cleanupDB()
		return nil, err
	}

	workDir, err := os.MkdirTemp("", "apiserver-it-*")
	if err != nil {
		sm.cleanupDB()
		return nil, fmt.Errorf("create work dir failed: %v", err)
	}
	sm.workDir = workDir

	if err := sm.buildBinary(); err != nil {
		sm.Shutdown()
		return nil, err
	}

	port, err := freePort()
	if err != nil {
		sm.Shutdown()
		return nil, err
	}
	if err := sm.writeConf(port); err != nil {
		sm.Shutdown()
		return nil, err
	}

	if err := sm.startProcess(); err != nil {
		sm.Shutdown()
		return nil, fmt.Errorf("start server failed: %v", err)
	}

	sm.BaseURL = fmt.Sprintf("http://127.0.0.1:%d", port)
	if err := sm.waitReady(); err != nil {
		sm.Shutdown()
		return nil, err
	}
	return sm, nil
}

func (sm *ServerManager) initSchema() error {
	ddl, err := os.ReadFile(filepath.Join(RepoRoot(), "db_ddl.sql"))
	if err != nil {
		return fmt.Errorf("read db_ddl.sql failed: %v", err)
	}
	// db_ddl.sql creates its own database (open_bfe) via DROP/CREATE/USE
	// statements; strip them so tables are created inside the per-test database.
	var lines []string
	for _, line := range strings.Split(string(ddl), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "DROP DATABASE") ||
			strings.HasPrefix(trimmed, "CREATE DATABASE") ||
			strings.HasPrefix(trimmed, "USE ") {
			continue
		}
		lines = append(lines, line)
	}

	useDB, err := sql.Open("mysql", sm.adminDSN+sm.DBName+"?multiStatements=true")
	if err != nil {
		return fmt.Errorf("open test db failed: %v", err)
	}
	defer useDB.Close()
	if _, err := useDB.Exec(strings.Join(lines, "\n")); err != nil {
		return fmt.Errorf("init schema failed: %v", err)
	}
	return nil
}

func (sm *ServerManager) buildBinary() error {
	binName := "api-server"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}
	bin := filepath.Join(sm.workDir, binName)

	cmd := exec.Command("go", "build", "-o", bin, ".")
	cmd.Dir = RepoRoot()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("build api-server failed: %v", err)
	}
	return nil
}

func (sm *ServerManager) writeConf(port int) error {
	confDir := filepath.Join(sm.workDir, "conf")
	if err := os.MkdirAll(confDir, 0o755); err != nil {
		return err
	}

	for _, entry := range []string{"nav_tree.toml", "i18n"} {
		src := filepath.Join(RepoRoot(), "conf", entry)
		dst := filepath.Join(confDir, entry)
		if err := copyPath(src, dst); err != nil {
			return fmt.Errorf("copy conf %s failed: %v", entry, err)
		}
	}

	toml := fmt.Sprintf(`[Server]
ServerPort = %d
GracefulTimeOutInMs = 5000
MonitorPort = -1
BindAddress = "127.0.0.1"

[Loggers.access]
LogName = "access"
LogLevel = "INFO"
RotateWhen = "MIDNIGHT"
BackupCount = 1
Format = "[%%D %%T] [%%L] [%%S] %%M"
StdOut = true

[Databases.bfe_db]
DBName = "%s"
Addr = "%s"
Net = "tcp"
User = "%s"
Passwd = "%s"
MultiStatements = true
MaxAllowedPacket = 67108864
ParseTime = true
AllowNativePasswords = true
Driver = "mysql"
MaxOpenConns = 50
MaxIdleConns = 10

[Depends]
NavTreeFile = "${conf_dir}/nav_tree.toml"
I18nDir = "${conf_dir}/i18n"

[RunTime]
SkipTokenValidate = true
SessionExpireInDay = 10
StaticFilePath = "%s"
Debug = false
`, port, sm.DBName, mysqlAddr(sm.adminDSN), mysqlUser(sm.adminDSN), mysqlPassword(sm.adminDSN),
		filepath.ToSlash(filepath.Join(RepoRoot(), "static")))

	return os.WriteFile(filepath.Join(confDir, "api_server.toml"), []byte(toml), 0o644)
}

// mysqlAddr extracts "host:port" from a DSN like "user:pass@tcp(host:port)/".
func mysqlAddr(dsn string) string {
	start := strings.Index(dsn, "(")
	end := strings.Index(dsn, ")")
	if start > 0 && end > start {
		return dsn[start+1 : end]
	}
	return "127.0.0.1:3306"
}

func mysqlUser(dsn string) string {
	userinfo := dsn
	if at := strings.LastIndex(dsn, "@"); at > 0 {
		userinfo = dsn[:at]
	}
	if i := strings.Index(userinfo, ":"); i > 0 {
		return userinfo[:i]
	}
	return userinfo
}

func mysqlPassword(dsn string) string {
	userinfo := dsn
	if at := strings.LastIndex(dsn, "@"); at > 0 {
		userinfo = dsn[:at]
	}
	if i := strings.Index(userinfo, ":"); i > 0 {
		return userinfo[i+1:]
	}
	return ""
}

func (sm *ServerManager) startProcess() error {
	confDir := filepath.Join(sm.workDir, "conf")
	logDir := filepath.Join(sm.workDir, "log")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		return err
	}

	binName := "api-server"
	if runtime.GOOS == "windows" {
		binName += ".exe"
	}

	sm.cmd = exec.Command(filepath.Join(sm.workDir, binName), "-c", confDir, "-sc", "api_server.toml", "-l", logDir)
	sm.cmd.Stdout = os.Stdout
	sm.cmd.Stderr = os.Stderr
	return sm.cmd.Start()
}

func (sm *ServerManager) waitReady() error {
	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(sm.BaseURL + "/open-api/v1/meta")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if sm.cmd.ProcessState != nil && sm.cmd.ProcessState.Exited() {
			return fmt.Errorf("server exited before becoming ready")
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("server not ready within 60s")
}

// Shutdown stops the server process and drops the test database.
func (sm *ServerManager) Shutdown() {
	if sm.cmd != nil && sm.cmd.Process != nil {
		_ = sm.cmd.Process.Kill()
		_, _ = sm.cmd.Process.Wait()
	}
	sm.cleanupDB()
	if sm.workDir != "" {
		_ = os.RemoveAll(sm.workDir)
	}
}

func (sm *ServerManager) cleanupDB() {
	if sm.db != nil && sm.DBName != "" {
		_, _ = sm.db.Exec("DROP DATABASE IF EXISTS " + sm.DBName)
		sm.db.Close()
	}
}

// OpenDB returns a handle to the server database for direct assertions.
func (sm *ServerManager) OpenDB() (*sql.DB, error) {
	return sql.Open("mysql", sm.adminDSN+sm.DBName+"?parseTime=true")
}

func copyPath(src, dst string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return copyDir(src, dst)
	}
	bs, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, bs, 0o644)
}

func copyDir(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		if err := copyPath(filepath.Join(src, entry.Name()), filepath.Join(dst, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}
