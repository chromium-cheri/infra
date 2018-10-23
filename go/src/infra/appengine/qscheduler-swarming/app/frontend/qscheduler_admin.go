// Copyright 2018 The LUCI Authors.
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

package frontend

import (
	"context"
	"time"

	qscheduler "infra/appengine/qscheduler-swarming/api/qscheduler/v1"

	"infra/qscheduler/qslib/reconciler"
	"infra/qscheduler/qslib/scheduler"
)

type QSchedulerServerAdminImpl struct {
}

func (s *QSchedulerServerAdminImpl) CreateSchedulerPool(ctx context.Context, r *qscheduler.CreateSchedulerPoolRequest) (*qscheduler.CreateSchedulerPoolResponse, error) {
	sp := SchedulerPool{
		poolID:     r.PoolId,
		reconciler: reconciler.New(),
		scheduler:  scheduler.New(time.Now()),
		config:     &qscheduler.SchedulerPoolConfig{},
	}
	save(ctx, &sp)
	return &qscheduler.CreateSchedulerPoolResponse{}, nil
}

func (s *QSchedulerServerAdminImpl) CreateAccount(ctx context.Context, r *qscheduler.CreateAccountRequest) (*qscheduler.CreateAccountResponse, error) {
	sp := load(ctx, r.PoolId)
	sp.scheduler.AddAccount(ctx, r.AccountId, r.Config, r.InitialBalance)
	save(ctx, sp)
	return &qscheduler.CreateAccountResponse{}, nil
}

func (s *QSchedulerServerAdminImpl) ListAccounts(ctx context.Context, r *qscheduler.ListAccountsRequest) (*qscheduler.ListAccountsResponse, error) {
	sp := load(ctx, r.PoolId)
	resp := &qscheduler.ListAccountsResponse{
		Accounts: sp.scheduler.Config.AccountConfigs,
	}
	return resp, nil
}
