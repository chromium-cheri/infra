// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dumper

import (
	"context"
	"time"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"

	ufspb "infra/unifiedfleet/api/v1/models"
	"infra/unifiedfleet/app/controller"
	"infra/unifiedfleet/app/model/inventory"
	"infra/unifiedfleet/app/util"
)

type scanTableFn func(context.Context, string, *string) error

func scanTable(ctx context.Context, name string, fn indexTableFn) error {
	logging.Infof(ctx, "scanTable -- Starting benchmark %s", name)
	start := time.Now()
	for _, ns := range []string{util.OSNamespace} {
		newCtx, err := util.SetupDatastoreNamespace(ctx, ns)
		if err != nil {
			logging.Errorf(ctx, "scanTable -- internal error, can't setup namespace %s. %v", ns, err)
			continue
		}
		for startToken := ""; ; {
			f := func(newCtx context.Context) error {
				return fn(newCtx, ns, &startToken)
			}
			if err := datastore.RunInTransaction(newCtx, f, nil); err != nil {
				// Log the error. No point in throwing it here as it will be ignored
				logging.Errorf(newCtx, "Transaction error on benchmark %s in %s: %v", name, ns, err)
			}
			if startToken == "" {
				break
			}
		}
	}
	duration := time.Since(start)
	logging.Infof(ctx, "scanTable -- Done reading running benchmark %s; Time taken: %s", name, duration)
	return nil
}

// scanDUTBenchmark reads the entire machineLSE table in OS namespaces, calls
// GetDeviceData on the LSEs, and prints the results
func scanDUTBenchmark(ctx context.Context) error {
	f := func(ctx context.Context, ns string, token *string) error {
		var err error
		var lses []*ufspb.MachineLSE
		start := time.Now()
		lses, *token, err = inventory.ListMachineLSEs(ctx, pageSize, *token, nil, true)
		duration := time.Since(start)
		if err != nil {
			return errors.Annotate(err, "scanMachineLSEs[%s] -- Failed to list", ns).Err()
		}
		logging.Infof(ctx, "scanBenchmark -- Collected %v MachineLSEs in %s; Time taken: %s", len(lses), ns, duration.String())

		success := 0
		failure := 0
		start = time.Now()
		for _, lse := range lses {
			_, err := controller.GetChromeOSDeviceData(ctx, "", lse.GetName())
			if err != nil {
				failure += 1
				logging.Errorf(ctx, "scanMachineLSEs[%s] -- Failed to fetch", lse.GetName())
				continue
			}
			success += 1
			//logging.Debugf(ctx, "GetDeviceData for %s: %v", lse.GetName(), resp)
		}
		duration = time.Since(start)
		logging.Infof(ctx, "scanBenchmark -- GetChromeOSDeviceData finished; Success: %v Failure: %v; Time taken: %s", success, failure, duration.String())
		return nil
	}
	return indexTable(ctx, "GetChromOSDeviceData", f)
}
