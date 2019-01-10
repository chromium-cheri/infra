import {MDCTopAppBar} from '@material/top-app-bar/index';
import {MDCDrawer} from '@material/drawer';
import {MDCRipple} from '@material/ripple';
import './my-element.js';
import './bugs-page';
import './help-page';

import {LitElement, html} from '@polymer/lit-element';
import { connect } from  'pwa-helpers/connect-mixin.js';
import { store } from '../store.js';
import {incrementWhales, decrementWhales} from '../actions/app.js';
import { push } from '../actions/navigation';

/*
import page from 'page/page.mjs';

page.base('/');
page('/', home);
page('help', help);
page('bugs/:id', bugs);
page('*', notfound);

page();

function help(ctx) {
  debugger;
}

function home(ctx) {
  debugger;
}

function bugs(ctx) {
  debugger;
}

function notfound(ctx) {
  debugger;
}
*/

class AppShell extends connect(store)(LitElement) {
  static get is() {
      return 'app-shell';
  }

  constructor() {
    super();
  }

  connectedCallback() {
      super.connectedCallback();
  }

  static get properties() {
      return {
        _foo: {
          type: String,
        },
        _whales: {
          type: Number,
        },
        _routePath: {
          type: String,
        }
      };
  }

  stateChanged(state) {
    this._foo = state.app.foo;
    this._whales = state.app.whales;
    this._routePath = state.router.pathname;
  }

  render() {
    // It's kinda sketchy to include a stylesheet <link> element here, but
    // without it (even though it's included in the root index.html doc) 
    // none of the mdc styles apply (beacuse ShadowDOM...).
  return html`
    <link rel="stylesheet" href="/bundle-app-shell.css">
    <style>
      :host {
        display: block;
        padding: 1em;
      }
      :host([hidden]) {
        display: none;
      }
    </style>
    <h1>Route: ${this._routePath}</h1>
    <button
      @click="${() => store.dispatch(incrementWhales())}"
      class="mdc-button chops-button mdc-button--raised mdc-button--dense">increment whales</button>
    <button 
      @click="${() => store.dispatch(decrementWhales())}"
      class="mdc-button chops-button mdc-button--raised mdc-button--dense">decrement whales</button>
    <my-element foo="${this._foo}" whales="${this._whales}"></my-element>
    <help-page></help-page>
    <bugs-page></bugs-page>
    <slot></slot>
  `;
  }
}

customElements.define('app-shell', AppShell);

// Add some app-wide event listeners.
window.addEventListener('load', () => {
  const drawer = MDCDrawer.attachTo(document.querySelector('.mdc-drawer'));
  const topAppBar = MDCTopAppBar.attachTo(document.getElementById('app-bar'));
  topAppBar.setScrollTarget(document.getElementById('main-content'));
  topAppBar.listen('MDCTopAppBar:nav', (evt) => {
    drawer.open = !drawer.open;
  });
});

// Capture clicks from <a> elements that exist at page load. 
// TODO: something more robust.
document.querySelectorAll('a').forEach(a => {
  a.onclick = evt => {
    if (a.hostname != document.location.hostname) {
      return;
    }
    // TODO: search params
    store.dispatch(push(a.pathname));
    evt.preventDefault();
    evt.cancelBubble = true;
  }
});