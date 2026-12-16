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

package auth

import (
	"net/http"
	"strings"

	"github.com/bfenetworks/api-server/lib/xerror"
	"github.com/bfenetworks/api-server/lib/xreq"
	"github.com/bfenetworks/api-server/model/iauth"
	"github.com/bfenetworks/api-server/stateful/container"
)

// UserCreateParam Request Param
// AUTO GEN BY ctrl, MODIFY AS U NEED
type UserCreateParam struct {
	UserName *string `json:"user_name" uri:"user_name" validate:"required,username"`
	Password *string `json:"password" uri:"password" validate:"omitempty,password"`
	IsAdmin  bool    `json:"is_admin" uri:"is_admin"`
	Type     string  `json:"type" uri:"password" validate:"required,oneof=jwt normal"`
}

// UserCreateRoute route
// AUTO GEN BY ctrl, MODIFY AS U NEED
var UserCreateEndpoint = &xreq.Endpoint{
	Path:       "/auth/users",
	Method:     http.MethodPost,
	Handler:    xreq.Convert(UserCreateAction),
	Authorizer: iauth.FA(iauth.FeatureUser, iauth.ActionCreate),
}

// AUTO GEN BY ctrl, MODIFY AS U NEED
func newUserCreateParam(req *http.Request) (*UserCreateParam, error) {
	param := &UserCreateParam{
		Type: "normal",
	}
	err := xreq.BindJSON(req, param)
	return param, err
}

// reservedUserNames 创建用户时禁止使用的保留名（防止冒用系统内置身份）
var reservedUserNames = map[string]bool{
	"admin":  true,
	"root":   true,
	"system": true,
}

func userCreateActionProcess(req *http.Request, param *UserCreateParam) error {
	scope := iauth.ScopeSystem
	if !param.IsAdmin {
		scope = iauth.ScopeProduct
	}

	return container.AuthenticateManager.CreateUser(req.Context(), &iauth.UserParam{
		Name:     param.UserName,
		Password: param.Password,
		Scopes:   []string{scope},
	})
}

var _ xreq.Handler = UserCreateAction

// UserCreateAction action
// AUTO GEN BY ctrl, MODIFY AS U NEED
func UserCreateAction(req *http.Request) (interface{}, error) {
	param, err := newUserCreateParam(req)
	if err != nil {
		return nil, err
	}

	if reservedUserNames[strings.ToLower(*param.UserName)] {
		return nil, xerror.WrapParamErrorWithMsg("User Name %s Is Reserved", *param.UserName)
	}

	if param.Type == "normal" {
		if param.Password == nil {
			return nil, xerror.WrapParamErrorWithMsg("Password Must Set When Type Is normal")
		}
	}

	return nil, userCreateActionProcess(req, param)
}
