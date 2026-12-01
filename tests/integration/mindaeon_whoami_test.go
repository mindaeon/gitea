// Copyright 2026 Mindaeon. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"net/http"
	"testing"

	auth_model "gitea.dev/models/auth"
	"gitea.dev/models/unittest"
	user_model "gitea.dev/models/user"
	"gitea.dev/modules/setting"
	"gitea.dev/tests"

	"github.com/stretchr/testify/assert"
)

type whoamiAnswer struct {
	Login     string `json:"login"`
	ID        int64  `json:"id"`
	IsAdmin   bool   `json:"is_admin"`
	SourceID  int64  `json:"source_id"`
	LoginName string `json:"login_name"`
}

func TestMindaeonWhoami(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	user2 := unittest.AssertExistsAndLoadBean(t, &user_model.User{Name: "user2"})
	admin := unittest.AssertExistsAndLoadBean(t, &user_model.User{Name: "user1"})

	t.Run("SignedIn", func(t *testing.T) {
		session := loginUser(t, "user2")
		resp := session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK)
		var got whoamiAnswer
		DecodeJSON(t, resp, &got)
		assert.Equal(t, whoamiAnswer{Login: "user2", ID: user2.ID, IsAdmin: false, SourceID: user2.LoginSource, LoginName: user2.LoginName}, got)
		assert.Equal(t, "no-store", resp.Header().Get("Cache-Control"))
		assert.Empty(t, resp.Header().Get("Access-Control-Allow-Origin"))
		assert.Empty(t, resp.Header().Get("Set-Cookie"))
	})

	t.Run("Admin", func(t *testing.T) {
		session := loginUser(t, "user1")
		resp := session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK)
		var got whoamiAnswer
		DecodeJSON(t, resp, &got)
		assert.Equal(t, "user1", got.Login)
		assert.Equal(t, admin.ID, got.ID)
		assert.True(t, got.IsAdmin)
	})

	t.Run("AnotherPersonsCookie", func(t *testing.T) {
		// Each session answers for its own person only.
		var a, b whoamiAnswer
		DecodeJSON(t, loginUser(t, "user2").MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK), &a)
		DecodeJSON(t, loginUser(t, "user4").MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK), &b)
		assert.Equal(t, "user2", a.Login)
		assert.Equal(t, "user4", b.Login)
		assert.NotEqual(t, a.ID, b.ID)
	})

	t.Run("SignedOut", func(t *testing.T) {
		resp := MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusUnauthorized)
		assert.NotContains(t, resp.Body.String(), "user2")
	})

	t.Run("ForgedCookie", func(t *testing.T) {
		req := NewRequest(t, "GET", "/-/mindaeon/whoami")
		req.AddCookie(&http.Cookie{Name: setting.SessionConfig.CookieName, Value: "0123456789abcdef"})
		MakeRequest(t, req, http.StatusUnauthorized)
	})

	t.Run("TokenIsNotASession", func(t *testing.T) {
		// A personal access token is not a browser session: it is not answered.
		token := getUserToken(t, "user2", auth_model.AccessTokenScopeReadUser)
		MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami").AddTokenAuth(token), http.StatusUnauthorized)
		req := NewRequest(t, "GET", "/-/mindaeon/whoami")
		req.SetBasicAuth("user2", userPassword)
		MakeRequest(t, req, http.StatusUnauthorized)
	})

	t.Run("MustChangePasswordIsNotAPersonYet", func(t *testing.T) {
		session := loginUser(t, "user4")
		u := unittest.AssertExistsAndLoadBean(t, &user_model.User{Name: "user4"})
		u.MustChangePassword = true
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "must_change_password"))
		session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusUnauthorized)
		u.MustChangePassword = false
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "must_change_password"))
		session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK)
	})

	t.Run("ProhibitedOrInactiveIsNotAPerson", func(t *testing.T) {
		session := loginUser(t, "user5")
		u := unittest.AssertExistsAndLoadBean(t, &user_model.User{Name: "user5"})
		u.ProhibitLogin = true
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "prohibit_login"))
		session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusUnauthorized)
		u.ProhibitLogin = false
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "prohibit_login"))
		session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusOK)
		u.IsActive = false
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "is_active"))
		session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusUnauthorized)
		u.IsActive = true
		assert.NoError(t, user_model.UpdateUserCols(t.Context(), u, "is_active"))
	})

	t.Run("ImpersonationIsNotThePerson", func(t *testing.T) {
		// An administrator impersonating user2 is not user2 at the page.
		session := loginUser(t, "user1")
		session.MakeRequest(t, NewRequest(t, "POST", "/-/admin/users/2/impersonate"), http.StatusOK)
		resp := session.MakeRequest(t, NewRequest(t, "GET", "/-/mindaeon/whoami"), http.StatusUnauthorized)
		assert.NotContains(t, resp.Body.String(), "user2")
	})

	t.Run("OnlyGet", func(t *testing.T) {
		session := loginUser(t, "user2")
		req := NewRequest(t, "POST", "/-/mindaeon/whoami")
		session.MakeRequest(t, req, http.StatusMethodNotAllowed)
	})
}
