// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package suitelimits implements the tooling to limit CTP requests to 3 DUT
// hours in total. This project was implemented, inline, in CTPv1 but is being
// generalized here.
package suitelimits

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	buildbucket "go.chromium.org/luci/buildbucket/proto"
)

const (
	hour                  = 60 * 60
	DutHourMaximumSeconds = 60

	dutPoolQuota     = "DUT_POOL_QUOTA"
	managedPoolQuota = "MANAGED_POOL_QUOTA"
	quota            = "quota"
	schedukePool     = "schedukeTest"
)

type suiteLimitEntry struct {
	suiteName        string
	pool             string
	exemptionGranted bool
	totalDUTHours    time.Duration
	perTaskLastSeen  map[int64]time.Time
}

type suiteLimitCache struct {
	cache  map[string]*suiteLimitEntry
	access sync.Mutex
}

var (
	// suiteLimitsTracker is the cache that we will continually update to track each
	// request's total DUT hour usage. It's string key will be determined by the
	// caller but must represent a unique request.
	suiteLimitsTracker = suiteLimitCache{
		cache:  map[string]*suiteLimitEntry{},
		access: sync.Mutex{},
	}
)

// IsExempt determines if the entry is exempt from the SuiteLimits restrictions.
// Eligible exemptions are:
//  1. Request is running in a private pool
//  2. Explicit exemption granted in the config file
//
// NOTE: must only be called within a mutex locked outer function.
func IsExempt(entry *suiteLimitEntry) bool {
	// If exemption is already granted then skip checking eligibility again.
	if entry.exemptionGranted {
		return true
	}

	// If the pool is running in a private pool then we will not enact
	// SuiteLimit's rules on it.
	if entry.pool != dutPoolQuota && entry.pool != managedPoolQuota && entry.pool != quota && entry.pool != schedukePool {
		entry.exemptionGranted = true
		return true
	}

	// If the request's suite has been granted an explicit exemption then do not
	// enact SuiteLimit's rules on it.
	for _, exemption := range exemptions {
		if entry.suiteName == exemption.suiteName {
			entry.exemptionGranted = true
			return true
		}
	}

	// If non of the approved exemptions have applied for this request then it
	// is not exempt from Suite Limit's
	return false
}

// AddRequestTask adds a new tracking bbid for the request set with the start
// time set to the current time.time value when the addition is made.
func AddRequestTask(requestName, suiteName, taskName, pool string, taskBBID int64) error {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	fmt.Printf("Adding request %s for task name %s at bbid %d on suite %s in pool %s\n", requestName, taskName, taskBBID, suiteName, pool)

	if _, ok := suiteLimitsTracker.cache[requestName]; !ok {
		newEntry := &suiteLimitEntry{
			suiteName:       suiteName,
			totalDUTHours:   hour,
			perTaskLastSeen: map[int64]time.Time{},
		}

		// newEntry.exemptionGranted = IsExempt(newEntry)
		suiteLimitsTracker.cache[requestName] = newEntry
	}

	requestEntry := suiteLimitsTracker.cache[requestName]
	// Set the startTime for the task request to the current time.
	startTime := time.Now()
	requestEntry.perTaskLastSeen[taskBBID] = startTime

	// Send an initial entry to the metrics log.
	metricsChan <- trackingMetric{
		requestName:     requestName,
		suiteName:       suiteName,
		taskName:        taskName,
		taskBBID:        taskBBID,
		lastSeen:        startTime,
		currentlySeenAt: startTime,
		delta:           0,
	}

	return nil

}

// UpdateTotalTime updates the total request time of the passed in unique
// request set by the amount of time it's been since the passed in BBID has been
// seen.
func UpdateTotalTime(requestName, suiteName, taskName string, taskBBID int64) (bool, error) {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	requestEntry, ok := suiteLimitsTracker.cache[requestName]
	if !ok {
		return false, fmt.Errorf("requestName %s was not seen in the tracking cache", requestName)
	}

	if _, ok := requestEntry.perTaskLastSeen[taskBBID]; !ok {
		return false, fmt.Errorf("bbid %d was not seen in the tracking cache for request %s", taskBBID, requestName)
	}

	// Add the difference in time since the last tick to the total DUT hour time
	// for the request.
	lastSeen := requestEntry.perTaskLastSeen[taskBBID]
	timeDelta := time.Since(lastSeen)
	requestEntry.totalDUTHours += timeDelta

	// Update the last seen time to the current time.
	updateTime := time.Now()
	requestEntry.perTaskLastSeen[taskBBID] = updateTime
	item := trackingMetric{
		requestName:     requestName,
		suiteName:       suiteName,
		taskName:        taskName,
		taskBBID:        taskBBID,
		lastSeen:        lastSeen,
		currentlySeenAt: updateTime,
		delta:           timeDelta,
	}

	// Send a metric log of the update task.
	metricsChan <- item

	// If the suite has exceeded the limit and is non-exempt return true to
	// signal the cancel tasks start.
	if !requestEntry.exemptionGranted && int(requestEntry.totalDUTHours.Seconds()) >= DutHourMaximumSeconds {
		fmt.Printf("no exemption granted and total dut time of %f seconds exceeded %d maximum\n", requestEntry.totalDUTHours.Seconds(), DutHourMaximumSeconds)
		return true, nil
	}

	return false, nil
}

// GetTotalDUTHours returns the total DUT hour usage for the given request.
func GetTotalDUTHours(requestName string) (time.Duration, error) {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	requestEntry, ok := suiteLimitsTracker.cache[requestName]
	if !ok {
		return 0, fmt.Errorf("no entry in suite limits for the requestName %s", requestName)
	}

	return requestEntry.totalDUTHours, nil

}

// ExceededLimit returns if the provided request has exceeded the DUT hour
// limit.
func ExceededLimit(requestName string) (bool, error) {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	requestEntry, ok := suiteLimitsTracker.cache[requestName]
	if !ok {
		return false, fmt.Errorf("no entry in suite limits for the requestName %s", requestName)
	}

	return (requestEntry.totalDUTHours.Seconds() >= DutHourMaximumSeconds), nil
}

// HasExemption returns if the provided request has an active exemption from the
// Suite Limits service.
func HasExemption(requestName string) (bool, error) {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	requestEntry, ok := suiteLimitsTracker.cache[requestName]
	if !ok {
		return false, fmt.Errorf("no entry in suite limits for the requestName %s", requestName)
	}

	return requestEntry.exemptionGranted, nil
}

// CancelTasks sends a BuildBucket Cancel request for each bbid being tracked in
// the entry. This should only be called when the request has gone past the
// maximum allowed DUT hour time and it does not have an active exemption.
func CancelTasks(requestName string, bbClient buildbucket.BuildsClient) error {
	suiteLimitsTracker.access.Lock()
	defer suiteLimitsTracker.access.Unlock()

	ctx := context.Background()
	entry, ok := suiteLimitsTracker.cache[requestName]
	if !ok {
		return fmt.Errorf("cancelTasks() failed: requestName %s was not seen in the tracking cache", requestName)
	}

	for bbid := range entry.perTaskLastSeen {
		request := &buildbucket.CancelBuildRequest{
			Id:              bbid,
			SummaryMarkdown: "SUITE EXECUTION TIME LIMIT EXCEEDED: go/suitelimits-faqs",
		}

		_, err := bbClient.CancelBuild(ctx, request)
		if err != nil {
			return err
		}
	}

	return nil
}

type safeRequestToTargetChainMap struct {
	requestToTargetChainMap map[string]map[string]string
	mutex                   sync.Mutex
}

var requestMap = &safeRequestToTargetChainMap{
	requestToTargetChainMap: nil,
}

// SetSafeRequestMap stores the state keeper's requestToTargetChainMap in an
// immutable global variable in the SuiteLimits package.
func SetSafeRequestMap(requestToTargetChainMap map[string]map[string]string) error {
	requestMap.mutex.Lock()
	defer requestMap.mutex.Unlock()

	if requestMap.requestToTargetChainMap != nil {
		return fmt.Errorf("the request map cannot be set twice")
	}

	requestMap.requestToTargetChainMap = requestToTargetChainMap

	return nil
}

// ExtractTarget extracts the target key from the shard name so that
// we can use it to fetch from requestToTargetChainMap.
func ExtractTarget(shardName string) (string, error) {
	index := strings.IndexRune(shardName, ']')

	if index == -1 {
		return "", fmt.Errorf("the shard name %s was improperly formatted. it did not follow the form of [<targetName]-shard-N", shardName)
	}

	return shardName[:index+1], nil
}

// FetchActualRequestKey gets the original request key for the given target and
// shared key. This is required since CTPv2 merges the requests for execution
// but SuiteLimits needs to track the unmerged requests.
func FetchActualRequestKey(sharedKey, target string) (string, error) {
	requestMap.mutex.Lock()
	defer requestMap.mutex.Unlock()

	if requestMap.requestToTargetChainMap == nil {
		return "", fmt.Errorf("the request map was never initialized")
	}

	innerMap, ok := requestMap.requestToTargetChainMap[sharedKey]
	if !ok {
		return "", fmt.Errorf("shared request key %s was not seen in the request map", sharedKey)
	}

	if realKey, ok := innerMap[target]; ok {
		return realKey, nil
	}
	panic(fmt.Sprintf("target %s was not found in the inner map for shared request key %s", target, sharedKey))

	// return "", fmt.Errorf("target %s was not found in the inner map for shared request key %s", target, sharedKey)
}
