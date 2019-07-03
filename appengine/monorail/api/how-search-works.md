# How Search Works in Monorail

## Overview

At a high-level, a search query hits the API or is initiated by an HTTP
handler in Monorail, th

HTTP request from a user
                  |
+-----------------v--------------------------+
| Monorail GAE instances (default)           |
+-----------------+--------------------------+
                  |
+-----------------v--------------------------+
| Monorail GAE instances (besearch)          |
+-----------------+--------------------------+
                  |
+-----------------v------------------------------+
| 10 MySQL database replicas                     |
+------------------------------------------------+

The code for the `besearch` module is the same as the `default` module. The
`default` module calls the `besearch` module over HTTP. See
[`FrontendSearchPipeline_StartBackendSearchCall`](../search/frontendsearchpipeline.py)
for details on how this call is made.

Search is split out into a separate GAE module so that the CPU-intensive
handling of search results does not take up resources on GAE instances
that might otherwise be serving other user-facing requests.

## Sharding

To reduce load on any one MySQL replica, queries are sharded. This means for
every issue search, Monorail executes 10 SQL queries, one for each database
replica. Each query is responsible for fetching 1/10th of the issues.

This is accomplished using the columns `Issue.shard` and `IssueSnapshot.shard`.
The value of the `shard` columns is always set to `issue_id % 10`. So for
instance, the SQL query sent to `replica-g2-05` will include:

```
WHERE Issue.shard = 5
```
