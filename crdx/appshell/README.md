# Chops App Shell Demo

## Running locally

```
npm install
npm run dev-server
```

Then browse to http://localhost:8080 to see the demo.

## Concepts

- Redux for state management
- Web Components
  - lit-element based
  - incorporates material.io web components where it can
- Client-side navigation
  - uses redux-first approach to routing and navigation
  - current route information can be read from redux state via `router.pathname` etc.
  - navigate by dispatching actions to `store` rather than updating `window.location` or directly interacting with the HTML5 history API.
- Webpack config
  - works with ES2015 features
  - builds single js bundle
  - builds single css bundle from .scss
- NPM (no bower)
  - package.json includes `dev-server` command to run webpack-dev-server such that client-side nav demos load properly
