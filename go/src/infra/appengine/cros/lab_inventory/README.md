# Chrome OS Lab Inventory AppEngine Service

Chrome OS Lab inventory is a service which manages lab configs of all devices in
ChromeOS.

Services maintained: - Inventory v2 (Go Service) - Manual Repair App
(LitElement, Redux, TypeScript)

### Full Deployment

For service-based deployments, please refer to the Deployment sections of each
service in this readme.

To deploy all services to staging, run the following:

```bash
# Upload and promote the Go service and Manual Repair App to staging
make up-dev-all
```

To deploy all services to production, run the following:

```bash
# Deploy the Go service and Manual Repair App to production without routing traffic to them
make up-prod-all

# Route all traffic to the uploaded Go service
make switch-prod-all
```

To route new traffic for the Prod version of Manual Repair App, please visit
[GAE dashboard](https://pantheon.corp.google.com/appengine/versions?project=cros-lab-inventory&serviceId=manual-repair)
and switch to the appropriate version.

## Inventory v2 Go Service

### Development

Run this for a devserver at http://localhost:8082:

```bash
make dev
```

### Deployment

To deploy staging, run the following:

```bash
# Upload and promote the Go service to staging
make up-dev
```

To deploy production, run the following:

```bash
# Deploy the Go service to production without routing traffic to it
make up-prod

# Route all traffic to the uploaded Go service
make switch-prod
```
