To clobber or create the spanner schema from scratch, run:

```
gcloud spanner databases ddl update testresults --instance=test-instance --ddl="$(< schema.ddl)"
```

May sure you have env set up properly for flex, e.g.:

```
GOOGLE_APPLICATION_CREDENTIALS=/usr/local/google/home/$USER/Downloads/shamwow-<some id>.json
GOOGLE_CLOUD_PROJECT=shamwow-191817
GCLOUD_PROJECT=shamwow-191817
GAE_SERVICE=default
GAE_VERSION=default
```

To start the server:

```
go run main.go
```

