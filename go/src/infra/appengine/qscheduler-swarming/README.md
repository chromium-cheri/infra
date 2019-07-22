This appengine app runs a quotascheduler server.

Note: The current deployment of this service is via kubernetes, rather than
appengine. The kubernetes server code is build from this same source tree, via
`make build-docker-image`. Instructions for deploying this are available at
infra/infra_internal/services/deployments/qscheduler-[dev,prod]