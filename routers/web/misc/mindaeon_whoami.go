// Copyright 2026 Mindaeon. All rights reserved.
// SPDX-License-Identifier: MIT

package misc

import (
	"net/http"

	"gitea.dev/routers/common"
	auth_service "gitea.dev/services/auth"
	"gitea.dev/services/context"
)

// MindaeonWhoami is Mindaeon's read-only answer to "whose web session is this?".
//
// It answers only for a signed-in browser session (never a token, basic auth or any other
// way of signing in), has no side effects, sets no cookie and no CORS header, and is never
// cached. A session that is not a person at a page yet (an account that still has to be
// activated, may not sign in, or must change its password) is answered 401 like no session,
// and so is a session an administrator is impersonating someone through: it is not that
// person at the page.
func MindaeonWhoami(ctx *context.Context) {
	h := ctx.Resp.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")

	doer := ctx.Doer
	if doer == nil || ctx.Session == nil || ctx.Data["AuthedMethod"] != (&auth_service.Session{}).Name() ||
		context.IsDoerSessionImpersonated(ctx.Session) {
		mindaeonWhoamiRefuse(ctx)
		return
	}
	check := common.CheckSignedInUser(doer, ctx.Session)
	if check.NeedActivateAccount || check.LoginIsProhibited || check.NeedChangePassword {
		mindaeonWhoamiRefuse(ctx)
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

func mindaeonWhoamiRefuse(ctx *context.Context) {
	ctx.JSON(http.StatusUnauthorized, map[string]string{"message": "not signed in"})
}
