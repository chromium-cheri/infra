# cr-audit-commits

## What is this app?

cr-audit-commits is a GAE go app inteneded to verify that changes landed in the
git repositories monitored, comply with certain policies. E.g. Timely code
review approvals, automated rolls only modify allowed files, automated reverts
always identify a valid CI failure, release branch merges have correct
approvals, etc.

## What can it do?

Monitor a ref in a git repo continuously, apply custom rules to relevant commits
to decide if they comply with policies, issue notifications (bug filing, email
sending) if a violation is detected.

At the moment, in order to decide whether a policy has been broken, the
application has access to the commit's information as exposed by gitiles, the
originating changelist information as exposed by gerrit and information from
the continuous integration system, i.e. chromium's main waterfall.

## How does it work?

### Scheduler

A [Scheduler][Scheduler] cron job periodically runs and it iterates over the
configured repositories defined in the [RuleMap][RuleMap], it resolves any
dynamic refs and creates datastore entries for any monitored repos that do not
have it yet (i.e. for the first run after a repo has been added to the
configuration or when a dynamic ref changes) It then schedules audit tasks for
each monitored repository.

### Audit Task

The [audit task][audit task] is a TaskQueue task that does the following
* Requests a log from gitiles since the last known commit,
* Each commit is checked with a function defined by the ruleset to see if the
  commit is relevant and needs to be audited [matches]
* Creates a [datastore entry][Relevant Commit] for each new commit that needs
  to be audited.
* Updates the datastore entry for the repo with the newest LastKnownCommit.
* [Scans the datastore][Perform Scheduled Audits]to get the commits that have
  not yet been audited.
  * A [pool of worker goroutines][Worker Pool] are started and a job for
    auditing each commit will be sent to this pool.
    * Each worker will then take one job, and execute each of the
      [rules](#how-rules-work) for that commit, determine the status of the
      commit based on the result of the rules and send it back to the main
      goroutine.
    * If any of the rules cannot be decided e.g. due to a failure in another
      service, the current approach is for the rule to panic and for the worker
      to recover, increment the number of retries attempted for the commit and
      move on. There is a [bug][Bug to stop using panics] to change this to
      regular golang error handling.
  * The main routine then saves the statuses of all the audited commits in a
    a [single batch][Batch Update] to the datastore.
  * After this, the  task [scans the datastore][Notifier] for all the commits
    that need a notification to be sent, sends the notification, and saves a
    notification state to the datastore (E.g. to avoid repeated notifications
    for the same reason if for example the task issuing the notification times
    out).

### How Rules Work

How can I use this? Extend it?
- Adding a repo
- Adding a rule
- Adding a notification function

### Notifications

### Data Model

## Maintenance and Misc Quirks

### Deployment procedure

### Known Issues

[Audit Task]: https://cs.chromium.org/chromium/infra/go/src/infra/appengine/cr-audit-commits/app/auditor.go?rcl=f1ba458bda5f6cc5066e2bbcc0d95204f7c5093a&l=35
[Scheduler]:
[RuleMap]:
[Matches]:
[Relevant Commit]:
[Perform Scheduled Audits]:
[Worker Pool]:
[Batch Update]:
[Bug to stop using panics]:
[Notifier]: https://osscs.corp.google.com/chromium/infra/infra/+/master:go/src/infra/appengine/cr-audit-commits/app/auditor.go;l=273?q=notifyAboutVio&ss=chromium%2Finfra%2Finfra
