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

