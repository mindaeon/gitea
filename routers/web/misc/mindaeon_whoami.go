// Copyright 2026 Mindaeon. All rights reserved.
// SPDX-License-Identifier: MIT

package misc

import (
	"net/http"

	auth_service "gitea.dev/services/auth"
	"gitea.dev/services/context"
)

// MindaeonWhoami is Mindaeon's read-only answer to "whose web session is this?".
//
// It answers only for a signed-in browser session (never a token, basic auth or any other
// way of signing in), has no side effects, sets no cookie and no CORS header, and is never
// cached. A session that still has to change its password, or whose account may not sign in,
// is not a person at a page yet and is answered 401 like no session.
func MindaeonWhoami(ctx *context.Context) {
	h := ctx.Resp.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")

	doer := ctx.Doer
	if doer == nil || ctx.Data["AuthedMethod"] != (&auth_service.Session{}).Name() ||
		doer.ProhibitLogin || doer.MustChangePassword {
		ctx.JSON(http.StatusUnauthorized, map[string]string{"message": "not signed in"})
		return
	}
	ctx.JSON(http.StatusOK, map[string]any{
		"login":      doer.Name,
		"id":         doer.ID,
		"is_admin":   doer.IsAdmin,
		"source_id":  doer.LoginSource,
		"login_name": doer.LoginName,
	})
}
