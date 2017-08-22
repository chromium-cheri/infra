# cr-audit-commits

cr-audit-commits is a GAE go app inteneded to verify that automated accounts
with permissions to create and land changes in the chromium repositories adhere
to a set of defined policies.

The application works by periodically querying the head of the monitored
branches \(commit_scanner.go\) and scheduling audit jobs to be executed by a
separate periodic handler \(commit\_auditor.go\) for those commits whose author
and/or committer matches a hardcoded set of rules.

Further details can be read at [this design doc](go/commit-audit-app)
