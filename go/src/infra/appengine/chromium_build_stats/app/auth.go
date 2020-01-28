package main

import (
	"html/template"
	"net/http"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/server/auth"
	"google.golang.org/appengine"
	"google.golang.org/appengine/log"
)

func authPage(w http.ResponseWriter, req *http.Request, status int, tmpl *template.Template, u *auth.User, reqpath string) {
	ctx := appengine.NewContext(req)
	login, err := userLoginURL(ctx, reqpath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	logout, err := userLogoutURL(ctx, reqpath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.WriteHeader(status)
	// note: auth.CurrentUser doesn't return nil, but
	// we treat nil as anonuymous in template.
	if u != nil && u.Identity == identity.AnonymousIdentity {
		u = nil
	}
	data := struct {
		User   *auth.User
		Login  string
		Logout string
	}{
		User:   u,
		Login:  login,
		Logout: logout,
	}
	err = tmpl.Execute(w, data)
	if err != nil {
		log.Errorf(ctx, "tmpl: %v", err)
	}
}
