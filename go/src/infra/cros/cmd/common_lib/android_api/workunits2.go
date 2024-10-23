// Copyright 2024 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"context"
	"fmt"
	ab_qa "infra/cros/cmd/common_lib/ants-qa/androidbuildinternal/v3_qa_atp"
	ab_prod "infra/cros/cmd/common_lib/ants/androidbuildinternal/v3"
)

type WorkUnit interface {
	ab_prod.WorkUnit | ab_qa.WorkUnit
}

type WorkUnitListResponse interface {
	ab_prod.WorkUnitListResponse | ab_qa.WorkUnitListResponse
}

type WUService[wu WorkUnit, listResponse WorkUnitListResponse] struct {
	isProd bool

	prodClient *ab_prod.WorkunitService
	devClient  *ab_qa.WorkunitService
}

type WorkUnitService2[wu WorkUnit, listResponse WorkUnitListResponse] interface {
	Get(resourceID string) (wu, error)
	Insert(workunit wu) (wu, error)
	Update(resourceID string, workunit wu) (wu, error)
	Patch(resourceID string, workunit wu) (wu, error)
	List(ctx context.Context, invocationID string, options AndroidBuildAPIOptions) (listResponse, error)
}

// Get implementation for workunits.
func (w *WUService[wu, listResponse]) Get(resourceID string) (wu, error) {
	if w.isProd {
		call := w.prodClient.Get(resourceID)
		var prodWU interface{}
		prodWU, err := call.Do()

		if workUnit, ok := prodWU.(wu); ok {
			return workUnit, err
		} else {
			return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
		}
	} else {
		call := w.devClient.Get(resourceID)
		var devWU interface{}
		devWU, err := call.Do()

		if workUnit, ok := devWU.(wu); ok {
			return workUnit, err
		} else {
			return workUnit, fmt.Errorf("dev service did not return a work unit within the type constraint")
		}
	}
}

// Insert implementation for workunits.
func (w *WUService[wu, listResponse]) Insert(workUnit wu) (wu, error) {
	if w.isProd {
		if insertWU, ok := any(workUnit).(*ab_prod.WorkUnit); ok {
			call := w.prodClient.Insert(insertWU)
			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}
		} else {
			return workUnit, fmt.Errorf("prod service used but provided WU is a dev type WU")
		}
	} else {
		if insertWU, ok := any(workUnit).(*ab_qa.WorkUnit); ok {
			call := w.devClient.Insert(insertWU)

			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}

		} else {
			return workUnit, fmt.Errorf("dev service used but provided WU is a prod type WU")
		}
	}
}

func (w *WUService[wu, listResponse]) Update(resourceID string, workUnit wu) (wu, error) {
	if w.isProd {
		if insertWU, ok := any(workUnit).(*ab_prod.WorkUnit); ok {
			call := w.prodClient.Update(resourceID, insertWU)
			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}
		} else {
			return workUnit, fmt.Errorf("prod service used but provided WU is a dev type WU")
		}
	} else {
		if insertWU, ok := any(workUnit).(*ab_qa.WorkUnit); ok {
			call := w.devClient.Update(resourceID, insertWU)

			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}

		} else {
			return workUnit, fmt.Errorf("dev service used but provided WU is a prod type WU")
		}
	}
}

func (w *WUService[wu, listResponse]) Patch(resourceID string, workUnit wu) (wu, error) {
	if w.isProd {
		if insertWU, ok := any(workUnit).(*ab_prod.WorkUnit); ok {
			call := w.prodClient.Patch(resourceID, insertWU)
			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}
		} else {
			return workUnit, fmt.Errorf("prod service used but provided WU is a dev type WU")
		}
	} else {
		if insertWU, ok := any(workUnit).(*ab_qa.WorkUnit); ok {
			call := w.devClient.Patch(resourceID, insertWU)

			var retWU interface{}
			retWU, err := call.Do()
			if workUnit, ok := retWU.(wu); ok {
				return workUnit, err
			} else {
				return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
			}

		} else {
			return workUnit, fmt.Errorf("dev service used but provided WU is a prod type WU")
		}
	}
}

func (w *WUService[wu, listResponse]) List(ctx context.Context, invocationID string, options AndroidBuildAPIOptions) (listResponse, error) {
	var ret listResponse

	if w.isProd {
		call := w.prodClient.List().InvocationId(invocationID)
		if options.PageToken != "" {
			call = call.PageToken(options.PageToken)
		}

		maxResults := defaultMaxResults
		if options.MaxResults > 0 {
			maxResults = options.MaxResults
		}

		var retLR interface{}
		retLR, err := call.MaxResults(maxResults).Do()
		if err != nil {
			return ret, err
		}
		if workUnit, ok := retLR.(listResponse); ok {
			return workUnit, err
		} else {
			return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
		}
	} else {
		call := w.devClient.List().InvocationId(invocationID)
		if options.PageToken != "" {
			call = call.PageToken(options.PageToken)
		}

		maxResults := defaultMaxResults
		if options.MaxResults > 0 {
			maxResults = options.MaxResults
		}

		var retLR interface{}
		retLR, err := call.MaxResults(maxResults).Do()
		if err != nil {
			return ret, err
		}
		if workUnit, ok := retLR.(listResponse); ok {
			return workUnit, err
		} else {
			return workUnit, fmt.Errorf("prod service did not return a work unit within the type constraint")
		}
	}
}

// NewWorkUnit is a helper function to generate a new WorkUnit.
func NewWorkUnitGeneric[wu WorkUnit](parentWUId, invocationID, name string, childRunNumber, childShardNumber, childAttemptNumber int) wu {
	var ret interface{}

	ret = ab_prod.WorkUnit{
		InvocationId:       invocationID,
		ParentId:           parentWUId,
		Name:               name,
		State:              "RUNNING",
		ChildRunNumber:     int64(childRunNumber),
		ChildShardNumber:   int64(childShardNumber),
		ChildAttemptNumber: int64(childAttemptNumber),
	}

	wuRet := ret.(wu)
	return wuRet
}
