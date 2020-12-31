package main

import (
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net/http"
	"strings"

	"cloud.google.com/go/storage"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const oauthRedirectURI = "https://codereview.chromium.org/auth"
const oauthClientID = "454777737565-4fjrudo3j29gc68cuscq5gdenpec9jtc.apps.googleusercontent.com"

var oauthConf oauth2.Config

// UserInfoResponse represents google api response for /oauth2/v2/userinfo
type UserInfoResponse struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
}

func initOauth(ctx context.Context, bucket string) {
	client, err := storage.NewClient(ctx)
	if err != nil {
		log.Fatal(err)
	}
	obj := client.Bucket(rietveldBucket).Object("_oauth_key")
	r, err := obj.NewReader(ctx)
	if err != nil {
		log.Fatal(err)
	}
	key := make([]byte, r.Size())
	_, err = r.Read(key)
	if err != nil {
		log.Fatal(err)
	}
	oauthKey := strings.TrimSpace(string(key))
	oauthConf = oauth2.Config{
		ClientID:     oauthClientID,
		ClientSecret: oauthKey,
		RedirectURL:  oauthRedirectURI,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
		},
		Endpoint: google.Endpoint,
	}
}

// authHandler handles oauth callbacks and stores
func authHandler(w http.ResponseWriter, req *http.Request) {
	code := req.URL.Query().Get("code")
	if code == "" {
		http.Redirect(w, req, oauthConf.AuthCodeURL("session_id"),
			http.StatusTemporaryRedirect)
		return
	}
	token, err := oauthConf.Exchange(req.Context(), code)
	if err != nil {
		log.Printf("failed oauth exchange: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	client := oauthConf.Client(req.Context(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		log.Printf("failed to verify identify: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		log.Printf("error parsing oauth reponse: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	userInfoReponse := &UserInfoResponse{}
	json.Unmarshal(data, &userInfoReponse)
	// validate email, store stuff
	_ = userInfoReponse.Email
}
