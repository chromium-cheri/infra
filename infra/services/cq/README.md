# LUCI CQ.

***aka Commit Queue***

CQ is responsible for running tests for not yet submitted Gerrit Changes
and submitting the CLs using the Gerrit API if tests pass.

## Commit Queue Scripts

### Local testing

To run unit tests, use:

    ../../../test.py test infra_internal/services/cq --no-coverage

To run a subset of unit tests [in this case, the subset with names that contain
"verifi"], use:

    ../../../test.py test "infra_internal/services/cq:*verifi*" --no-coverage

## Design Overview

The commit queue process actually maintains two queues in two different threads.

  1. The **main thread** maintains a queue (but in no particular order) of
     CLs currently processed by CQ.
     It does the following in a tight loop:

        1. Scans for CLs from Gerrit with a CQ+1 or CQ+2 vote.
        2. Enqueues the newly found CLs above to the processing queue.
           Removes all CLs from the processing queue which were not found by the
           scan (i.e. a user has aborted CQ attempt).
        3. Runs verifiers on each of CL currently in processing queue. Notably,
           tryjob verifier schedules and waits for tryjobs testing a CL.
        4. Enqueues CLs which have passed all verifiers to the `ready_attempts`
           set.

     For busy repositories like chromium/src, the main thread is mostly blocked
     waiting on synchronous RPCs. To increase its throughput, some of these RPCs have
     been made "async":

       * RPCs to buildbucket for searching for existing jobs (but notably not
         scheduling new ones) are managed as futures. See `buildbucket_util.py`.
       * RPCs to scan Gerrit for CLs (see step 1 above), are performed in
         parallel in a thread pool.

   2. The **committer thread** works off `ready_attempts` set, also in no
      particular order, and attempts to land it by calling Gerrit Submit REST
      API.


### Life of a pending CL

If any verifier declares pending CL as `FAILED` OR if a submit operation is
rejected by Gerrit, then CQ cancels the attempt by removing CQ vote(s) that
triggered CQ and posts a comment explaining why.


### Verifiers

All verifiers are defined in `verifiers/` directory. The two most prominent are:
  * tryjob verifier in `verifiers/tryjob.py` which handles tryjob scheduling
    including retries and analysis, and
  * `verifiers/gerrit_cq_ability` ensures user triggering CQ can do so depending
    on approvals of a CL and membership of users in committer or dry runner
    groups.

## Configs

Each project with a CQ has a `commit-queue.cfg` containing text protobuf
config. The proto definition is in a different repository; the up-to-date
version is:
https://chromium.googlesource.com/infra/luci/luci-go/+/master/cq/api/config/v2/cq.proto

CQ relies on LUCI Config service for fetching `commit-queue.cfg` files from
each project, validating against CQ config validator app and exposing the valid
configs to CQ service.


## Deployment

CQ has two pieces to deploy: *CQ App Engine app* and the CQ service (i.e. code in
this dir).

### CQ App Engine App

There is a CQ App Engine App's purpose is validating CQ configs. The config
proto source of truth is located in its directory because every time you change
this proto, you typically need to redeploy the app. See more at:
https://chromium.googlesource.com/infra/luci/luci-go/+/master/cq

### CQ service

TODO(tandrii): link to internal documentation.
