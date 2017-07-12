# Cloud SQL Helper

`cloudsqlhelper` is a wrapper around
[Cloud SQL Proxy](https://cloud.google.com/sql/docs/mysql/sql-proxy) and
[migrate](https://github.com/mattes/migrate) schema migration tool.

## Why do schema migrations?

- [Schema migration](https://en.wikipedia.org/wiki/Schema_migration) wikipedia
  page
- [Database Migrations Done Right](http://www.brunton-spall.co.uk/post/2014/05/06/database-migrations-done-right/)
- [Evolutionary Database Design](https://martinfowler.com/articles/evodb.html)

## Prerequisites

In order to successfully use `cloudsqlhelper` you'll need:
- [Google Cloud SDK](https://cloud.google.com/sdk/)
- [Cloud SQL Proxy](https://cloud.google.com/sql/docs/mysql/sql-proxy) in `PATH`

After getting the SDK, set Application Default Credentials to self by running:

```shell
$ gcloud auth application-default login --no-launch-browser
```

This command tells Cloud SQL Proxy what credentials to use when connecting to
Cloud SQL.

## Tutorial

TODO

## Example dbs.yaml config

```yaml
databases:

# Per-developer DBs for local development and tinkering. Assumes each developer
# connects to single shared Cloud SQL instance as 'root' (passwordless), and
# uses their own 'dev-<user>' DB. The proxy socket is located at predefined
# path, so various external tools (like mysql client or GAE dev server) can
# easily connect to it.
- id: dev
  user: root
  db: dev-${user}
  cloud_sql_instance: cloud-project-dev:us-central1:sql-db-dev
  local_socket: /var/tmp/cloud-sql/cloud-project-dev:us-central1:sql-db-dev

# Single staging database shared by all developers, in the same cloud project.
- id: staging
  user: root
  db: staging
  cloud_sql_instance: cloud-project-dev:us-central1:sql-db-dev

# Production instance. Requires password, as a reminder that touching it is
# a big deal. Note that the primary authentication layer it Cloud IAM
# (it's handled by cloud_sql_proxy), so the password is mostly a precaution.
- id: prod
  user: root
  db: prod
  cloud_sql_instance: cloud-project-prod:us-central1:sql-db-prod
  require_password: true
```
