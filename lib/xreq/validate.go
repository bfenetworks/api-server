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

package xreq

import (
	"net"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

// 参数合法性条件的公共类型校验（与 docs/zh_cn/open_api/README.md 「公共参数类型」一致）
var (
	userNameCharSet  = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	lowerNameCharSet = regexp.MustCompile(`^[a-z0-9_-]+$`)
	portNameCharSet  = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	domainLabel      = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
)

func init() {
	mustRegister("username", validateUserName)
	mustRegister("password", validatePassword)
	mustRegister("pname", validateProductName)
	mustRegister("cname", validateClusterName)
	mustRegister("scname", validateSubClusterName)
	mustRegister("tname", validateTokenName)
	mustRegister("certname", validateCertName)
	mustRegister("domain", validateDomain)
	mustRegister("hostname", validateHostName)
	mustRegister("portname", validatePortName)
	mustRegister("expdate", validateExpiredDate)
	mustRegister("hostval", validateDomainOrIP)
}

func mustRegister(tag string, fn validator.Func) {
	if err := validate.RegisterValidation(tag, fn); err != nil {
		panic(err)
	}
}

// validateNameLike 通用名称校验：长度 [minLen, 64]，字符集 charset，不得以 ./-/_ 开头结尾
func validateNameLike(fl validator.FieldLevel, minLen int, charSet *regexp.Regexp) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	if len(s) < minLen || len(s) > 64 {
		return false
	}
	if strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	if !charSet.MatchString(s) {
		return false
	}
	return !strings.ContainsAny(s[:1]+s[len(s)-1:], ".-_")
}

// validateUserName 用户名：1-64，[A-Za-z0-9._-]，不以 ./-/_ 首尾
func validateUserName(fl validator.FieldLevel) bool {
	return validateNameLike(fl, 1, userNameCharSet)
}

// validateTokenName Token名：同用户名
func validateTokenName(fl validator.FieldLevel) bool {
	return validateNameLike(fl, 1, userNameCharSet)
}

// validateCertName 证书名：2-64，同用户名字符集
func validateCertName(fl validator.FieldLevel) bool {
	return validateNameLike(fl, 2, userNameCharSet)
}

// validateClusterName 集群名：1-64，[A-Za-z0-9._-]，不以 ./-/_ 首尾
func validateClusterName(fl validator.FieldLevel) bool {
	return validateNameLike(fl, 1, userNameCharSet)
}

// validateProductName 产品线名：2-64，小写字母/数字/-/_，不以 -/_ 首尾，不含 .
func validateProductName(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	if len(s) < 2 || len(s) > 64 || strings.Contains(s, ".") {
		return false
	}
	if !lowerNameCharSet.MatchString(s) {
		return false
	}
	return !strings.ContainsAny(s[:1]+s[len(s)-1:], "-_")
}

// validateSubClusterName 子集群名：2-64，小写字母/数字/-/_，不以 -/_ 首尾
func validateSubClusterName(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	if len(s) < 2 || len(s) > 64 {
		return false
	}
	if !lowerNameCharSet.MatchString(s) {
		return false
	}
	return !strings.ContainsAny(s[:1]+s[len(s)-1:], "-_")
}

// validatePassword 用户密码：8-72 字节，不含空白字符
func validatePassword(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	if len(s) < 8 || len(s) > 72 {
		return false
	}
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		if unicode.IsSpace(r) {
			return false
		}
		s = s[size:]
	}
	return true
}

// validateDomain 域名：合法域名或单级泛域名（*.example.com），总长度≤255
func validateDomain(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	return IsValidDomain(s)
}

// IsValidDomain 校验域名合法性（供 handler 复用）
func IsValidDomain(s string) bool {
	s = strings.TrimSuffix(s, ".")
	if s == "" || len(s) > 255 {
		return false
	}
	s = strings.TrimPrefix(s, "*.")
	if s == "" {
		return false
	}
	labels := strings.Split(s, ".")
	for _, label := range labels {
		if !domainLabel.MatchString(label) {
			return false
		}
	}
	return true
}

// validateDomainOrIP 合法域名或IP地址（健康检查 Host 等场景）
func validateDomainOrIP(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	return IsValidDomain(s) || net.ParseIP(s) != nil
}

// validateHostName 主机名：RFC 1123 主机名（标签 2-63）或 IPv4/IPv6 地址
func validateHostName(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	return IsValidHostName(s)
}

// IsValidHostName 校验主机名合法性（供 handler 复用）
func IsValidHostName(s string) bool {
	if net.ParseIP(s) != nil {
		return true
	}
	s = strings.TrimSuffix(s, ".")
	if s == "" || len(s) > 255 {
		return false
	}
	// RFC 1123 hostname: 字母数字连字符，标签 1-63；本系统要求标签长度≥2
	label := regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	for _, one := range strings.Split(s, ".") {
		if len(one) < 2 || !label.MatchString(one) {
			return false
		}
	}
	return true
}

// validatePortName 端口名：字母/数字/_/-，1-64 字符
func validatePortName(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	return len(s) >= 1 && len(s) <= 64 && portNameCharSet.MatchString(s)
}

// validateExpiredDate 证书过期时间：YYYY-MM-DD HH:MM:SS
func validateExpiredDate(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(string)
	if !ok {
		return false
	}
	_, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	return err == nil
}

// IsValidPoolNameSegment 校验实例池名称片段（PoolName 中前缀之后的部分）：
// 2-64 字符，小写字母/数字/-/_，不以 -/_ 开头结尾
func IsValidPoolNameSegment(s string) bool {
	if len(s) < 2 || len(s) > 64 {
		return false
	}
	if !lowerNameCharSet.MatchString(s) {
		return false
	}
	return !strings.ContainsAny(s[:1]+s[len(s)-1:], "-_")
}

// Validate 使用共享校验器校验结构体（供测试与编程场景使用）
func Validate(data interface{}) error {
	return validate.Struct(data)
}

var exportVersionPattern = regexp.MustCompile(`^\d{14}$`)

// IsValidExportVersion 校验 InnerAPI 导出配置的版本号格式：YYYYMMDDHHMMSS
func IsValidExportVersion(s string) bool {
	return exportVersionPattern.MatchString(s)
}
