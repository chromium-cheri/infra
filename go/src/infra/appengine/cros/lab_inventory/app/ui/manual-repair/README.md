# Setup

The current working directory is `$SRC_ROOT/infra/appengine/cros/lab_inventory/app/ui/manual-repair`, i.e. the directory that contains this file. Please `cd` into it for the commands below to work.

To get started, run:

```bash
npm install -g typescript
npm install -g polymer-cli
npm i
```

# Development

The project uses `webpack` and `webpack-dev-server`. From command line, run:

```bash
npm run dev
```

Then open http://localhost:8080 for the home page.

# Deployment

The app is built to be deployed with Google App Engine. The `app.yaml` is split into `app.stage.yaml` and `app.prod.yaml`. Currently, the only difference is the `NODE_ENV` environment variable. All Typescript is bundled into `dist/app.js` and loaded by the client browser in `index.html`.

To deploy, run:

```bash
# For staging server
make up-dev

# For production server
make up-prod
```

After following the on-screen prompts, the application will be deployed to https://manual-repair-dot-cros-lab-inventory-dev.appspot.com/ for stage and https://manual-repair-dot-cros-lab-inventory.appspot.com/ for prod.

Note that this deployment is only for the Manual Repair app and not the Go server. For that, please run the Make commands in the main directory.
