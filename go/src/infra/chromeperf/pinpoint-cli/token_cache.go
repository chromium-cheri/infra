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
	"context"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"

	"github.com/coreos/go-oidc/oidc"
)

type tokenCache struct {
	mu          sync.RWMutex
	file        string
	cachedToken []byte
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

// NewTokenCache will check whether the file exists and creates it with the provided cachedToken.
func newTokenCache(fileName string, cachedToken []byte) (*tokenCache, error) {
	// Ensure that the directory for the fileName exists, otherwise attempt to
	// create it. For directories, allow read-write-execute for owners only.
	if err := os.MkdirAll(filepath.Dir(fileName), 0700); err != nil {
		return nil, err
	}
	t, err := ioutil.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			// Do not allow non-owner reads nor writes.
			if err := ioutil.WriteFile(fileName, cachedToken, 0600); err != nil {
				return nil, err
			}
		}
		return nil, err
	}
	if cachedToken == nil {
		// Create the file with no contents.
		return &tokenCache{file: fileName, cachedToken: t}, nil
	}

	// Attempt to modify the contents of the cache by writing to a tempfile
	// first, then moving it to the filename where we want it.
	tmpFilename, err := writeToTempFile(fileName, cachedToken)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(tmpFilename, fileName); err != nil {
		return nil, err
	}
	return &tokenCache{file: fileName, cachedToken: cachedToken}, nil
}

// GetToken returns the cached token iff it is still valid.
func (t *tokenCache) GetToken(ctx context.Context, verifier *oidc.IDTokenVerifier) ([]byte, error) {
	t.mu.RLock()
	c := string(t.cachedToken)
	t.mu.RUnlock()

	_, err := verifier.Verify(ctx, c)
	if err != nil {
		return nil, err
	}
	return t.cachedToken, nil
}

// UpdateToken allows ensures that we're atomically updating the token cache file.
func (t *tokenCache) UpdateToken(newToken []byte) ([]byte, error) {
	t.mu.RLock()
	copyFilename := t.file
	t.mu.RUnlock()
	tmpFilename, err := writeToTempFile(copyFilename, newToken)
	if err != nil {
		return nil, err
	}
	if err := os.Rename(tmpFilename, copyFilename); err != nil {
		return nil, err
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cachedToken = newToken
	return t.cachedToken, nil
}
