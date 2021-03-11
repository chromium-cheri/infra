# Infra Stats UI

Project to display stats for infrastructure performance

## Backend

Running the server:

```sh
# Needs to be run the first time to set up BigQuery credentials
gcloud auth application-default login
cd server
go run main.go
```

This will set up the backend server running on port `8080`

You can test connectivity with a [request to localhost](http://localhost:8080/api/metrics?date=2020-12-14&metric=P50%20Runtime)

## Frontend

Running the frontend:

```sh
cd client
npm install
npm start
```

This will set up the frontend client running on port `3000` with an automatic
proxy to the backend server running on `8080`.  To view the UI, go to
[localhost:3000](http://localhost:3000)

## Deployment

```sh
cd client
npm run build
cd ../server
gcloud app deploy --project google.com:chrome-infra-stats
```

See the latest version at [https://chrome-infra-stats.googleplex.com/](https://chrome-infra-stats.googleplex.com/)

## [Roadmap](ROADMAP.md)
