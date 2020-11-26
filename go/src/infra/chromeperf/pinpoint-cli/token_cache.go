// Copyright 2020 The Chromium Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/coreos/go-oidc/oidc"
	"golang.org/x/oauth2"
)

type tokenBundle struct {
	AuthToken oauth2.Token
	IdToken   string `json:"id_token,omitempty"`
}

type tokenCache struct {
	mu            sync.RWMutex
	cacheFile     string
	cachedToken   tokenBundle
	cachedIdToken []byte
}

func writeToTempFile(fileName string, data []byte) (string, error) {
	f, err := ioutil.TempFile(filepath.Dir(fileName), "tmp-token-cache-*")
	defer f.Close()
	if err != nil {
		return "", err
	}
	if _, err := f.Write(data); err != nil {
		return "", err
	}
	return f.Name(), nil
}

func readOrCreate(filename string) ([]byte, error) {
	d, err := ioutil.ReadFile(filename)
	if err != nil {
		// Create the file with no contents.
		f, err := os.OpenFile(filename, os.O_CREATE|os.O_RDWR, 0600)
		if err != nil {
			// This is potentially a race, or the file already exists. We should
			// fail with the error.
			return nil, err
		}
		f.Close()
		return d, nil
	}
	return d, nil
}

// NewTokenCache will check whether the directory exists.
func newTokenCache(dir string) (*tokenCache, error) {
	// Ensure that the directory for the fileName exists, otherwise attempt to
	// create it. For directories, allow read-write-execute for owners only.
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}

	// Now set up a lock file, just for safety.
	lf, err := os.OpenFile(filepath.Join(dir, ".cache-lock"), os.O_CREATE|os.O_RDONLY, 0600)
	if err != nil {
		return nil, fmt.Errorf("Failed creating the lock file: %s", err)
	}
	defer func() {
		// Attempt to delete the file and ignore the error.
		lf.Close()
		os.Remove(lf.Name())
	}()

	res := &tokenCache{
		cacheFile: filepath.Join(dir, "cached-token"),
	}
	contents, err := readOrCreate(res.cacheFile)
	if err != nil {
		return nil, err
	}
	if len(contents) > 0 {
		if err := json.NewDecoder(bytes.NewReader(contents)).Decode(&res.cachedToken); err != nil {
			log.Printf("ERROR: Failed decoding cache; %s", err)
			// This is an invalid token, we should clear the cached token, but not fail.
			res.cachedToken = tokenBundle{}
		} else {
			if len(res.cachedToken.IdToken) == 0 {
				log.Printf("ERROR: Failed decoding cache; missing id_token")
				// This is also an invalid token, we should clear the cached token but not fail.
				res.cachedToken = tokenBundle{}
			}
		}
	}
	return res, nil
}

// GetToken returns the cached token iff it is still valid.
func (t *tokenCache) GetVerifiedOrRefreshedToken(ctx context.Context, verifier *oidc.IDTokenVerifier, oauth2Config *oauth2.Config) ([]byte, error) {
	t.mu.RLock()
	cachedToken := t.cachedToken
	cachedIdToken := t.cachedIdToken
	t.mu.RUnlock()

	updated := false
	if cachedToken.AuthToken.Expiry.Before(time.Now()) {
		// Attempt to refresh the token now.
		src := oauth2Config.TokenSource(ctx, &cachedToken.AuthToken)
		newToken, err := src.Token()
		if err != nil {
			return nil, err
		}
		if newToken.AccessToken != cachedToken.AuthToken.AccessToken {
			idTok, ok := newToken.Extra("id_token").(string)
			if !ok {
				return nil, fmt.Errorf("no id_token found in refreshed access token")
			}
			cachedToken.AuthToken = *newToken
			cachedToken.IdToken = idTok
			t.mu.Lock()
			t.cachedToken = cachedToken
			t.mu.Unlock()
			updated = true
		}
	}
	if !updated {
		return cachedIdToken, nil
	}

	_, err := verifier.Verify(ctx, string(cachedIdToken))
	if err != nil {
		return nil, err
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.cachedIdToken = []byte(cachedToken.IdToken)
	return t.cachedIdToken, nil
}

func inplaceUpdateFile(filename string, data []byte) error {
	tmpFilename, err := writeToTempFile(filename, data)
	if err != nil {
		return err
	}
	if err := os.Rename(tmpFilename, filename); err != nil {
		return err
	}
	return nil
}

// UpdateToken allows ensures that we're atomically updating the token cache file.
func (t *tokenCache) UpdateToken(token *oauth2.Token, verifier *oidc.IDTokenVerifier) ([]byte, error) {
	// Check first whether the data is valid.
	if token == nil {
		return nil, fmt.Errorf("token is nil")
	}

	// We need to have the token include an id_token for us.
	idToken, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, fmt.Errorf("token does not include an id_token")
	}

	t.mu.RLock()
	cf := t.cacheFile
	t.mu.RUnlock()

	// Encode the bundle as JSON.
	b := tokenBundle{
		AuthToken: *token,
		IdToken:   idToken,
	}
	jd, err := json.Marshal(&b)
	if err != nil {
		return nil, err
	}
	if err := inplaceUpdateFile(cf, jd); err != nil {
		return nil, err
	}

	t.mu.Lock()
	defer t.mu.Unlock()
	t.cachedToken.AuthToken = *token
	t.cachedToken.IdToken = idToken
	t.cachedIdToken = []byte(idToken)
	return t.cachedIdToken, nil
}
