# Chrome OS Lab Inventory AppEngine Service

Chrome OS Lab inventory is a service which manages lab configs of all devices
in ChromeOS.

## Main Go Service
### Development
Run this for a devserver at http://localhost:8082:

```bash
make dev
```

### Deployment
To deploy staging, run the following. Follow the on screen prompts to upload and promote the Go service and Manual Repair App to staging.

```bash
make up-dev
```

To deploy production, run the following. The first command will deploy both the Go service and Manual Repair App to production:

```bash
make up-prod
```

To route all traffic to the uploaded Go service, run second command:

```bash
make switch-prod
```

To route all new traffic for Manual Repair, use the [GAE dashboard](https://pantheon.corp.google.com/appengine/versions?project=cros-lab-inventory&serviceId=manual-repair).


## Manual Repair App
### Setup

The current working directory is `$SRC_ROOT/infra/appengine/cros/lab_inventory/app/ui/manual-repair`, i.e. the directory that contains this file. Please `cd` into it for the commands below to work.

To get started, run:

```bash
npm install -g typescript
npm install -g polymer-cli
npm i
```

### Development

The project uses `webpack` and `webpack-dev-server`. From command line, run:

```bash
npm run dev
```

Alternatively, in `$SRC_ROOT/infra/appengine/cros/lab_inventory/`, you can run:

```bash
make mr-dev
```

Then open http://localhost:8080 for the home page.

### Deployment

The app is built to be deployed with Google App Engine. The `app.yaml` is split into `app.stage.yaml` and `app.prod.yaml`. Currently, the only difference is the `NODE_ENV` environment variable. All Typescript is bundled into `dist/app.js` and loaded by the client browser in `index.html`.

Deploying this app will also deploy `$SRC_ROOT/infra/appengine/cros/lab_inventory/app/dispatch.yaml`, allowing routing to be set up between the Go service and Manual Repair.

Note that this deployment is only for the Manual Repair app and not the Go server.

To deploy, run:

```bash
# For staging server
make mr-up-dev

# For production server
make mr-up-prod
```

After following the on-screen prompts, the application will be deployed. Stage will be automatically promoted. To switch the Prod version, please visit [GAE dashboard](https://pantheon.corp.google.com/appengine/versions?project=cros-lab-inventory&serviceId=manual-repair) and switch to the appropriate version.
  - Stage: https://manual-repair-dot-cros-lab-inventory-dev.appspot.com/
  - Prod: https://manual-repair-dot-cros-lab-inventory.appspot.com/
