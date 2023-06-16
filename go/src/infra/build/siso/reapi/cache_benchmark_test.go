// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package reapi_test

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"os"
	"runtime"
	"testing"

	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"infra/build/siso/auth/cred"
	"infra/build/siso/reapi"
	"infra/build/siso/reapi/digest"
)

var (
	// digest file can be created by
	// $ cat out/siso/siso_metrics.json | jq -r '.digest' | sort | uniq > /tmp/digests.list
	getActionResultDigestFile  = flag.String("getactionresult_digest_file", "", "digest file for BenchmarkGetActionResult")
	getActionResultConcurrency = flag.Int("getactionresult_concurrency", runtime.NumCPU()*1024, "concurrency for BenchmarkGetActionResult")
)

// $ SISO_PROJECT=rbe-chrome-untrusted CGO_ENABLED=0 go test -bench GetActionResult ./reapi -v --getactionresult_digest_file /tmp/digests.list --getactionresult_concurrency 5120
func BenchmarkGetActionResult(b *testing.B) {
	ctx := context.Background()
	projectID := os.Getenv("SISO_PROJECT")
	flagSet := flag.NewFlagSet("BenchmarkGetActionResult", flag.ContinueOnError)
	envs := map[string]string{
		"SISO_REAPI_INSTANCE": os.Getenv("SISO_REAPI_INSTANCE"),
		"SISO_REAPI_ADDRESS":  os.Getenv("SISO_REAPI_ADDRESS"),
	}
	var reopt reapi.Option
	reopt.RegisterFlags(flagSet, envs)
	if *getActionResultDigestFile == "" {
		b.Skipf("--getactionresult_digest_file is not specified")
		return
	}
	digests, err := readDigestFile(*getActionResultDigestFile)
	if err != nil {
		b.Fatal(err)
	}
	reopt.UpdateProjectID(projectID)
	if !reopt.IsValid() {
		b.Skipf("reapi is not configured")
		return
	}
	b.Logf("use %s", reopt.Instance)
	authOpts := cred.AuthOpts()
	credential, err := cred.New(ctx, authOpts)
	if err != nil {
		b.Fatal(err)
	}
	client, err := reapi.New(ctx, credential, reopt)
	if err != nil {
		b.Fatal(err)
	}
	cacheStore := client.CacheStore()

	b.Logf("num digests %d", len(digests))
	b.Logf("limit concurrency to %d", *getActionResultConcurrency)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var eg errgroup.Group
		eg.SetLimit(*getActionResultConcurrency)
		for _, d := range digests {
			d := d // remove in go 1.21
			eg.Go(func() error {
				_, err := cacheStore.GetActionResult(ctx, d)
				switch status.Code(err) {
				case codes.NotFound, codes.Unavailable:
					// ignore
					return nil
				}
				return err
			})
		}
		err := eg.Wait()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func readDigestFile(fname string) ([]digest.Digest, error) {
	buf, err := os.ReadFile(fname)
	if err != nil {
		return nil, err
	}
	s := bufio.NewScanner(bytes.NewReader(buf))
	var digests []digest.Digest
	for s.Scan() {
		d, err := digest.Parse(s.Text())
		if err != nil {
			return nil, err
		}
		digests = append(digests, d)
	}
	err = s.Err()
	if err != nil {
		return nil, err
	}
	return digests, nil
}
