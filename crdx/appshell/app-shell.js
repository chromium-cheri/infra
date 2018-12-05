import {MDCTopAppBar} from '@material/top-app-bar/index';
import {MDCDrawer} from '@material/drawer';
import {LitElement} from '@polymer/lit-element';
import {MDCRipple} from '@material/ripple';

window.addEventListener('load', () => {
  const drawer = MDCDrawer.attachTo(document.querySelector('.mdc-drawer'));
  const topAppBar = MDCTopAppBar.attachTo(document.getElementById('app-bar'));
  topAppBar.setScrollTarget(document.getElementById('main-content'));
  topAppBar.listen('MDCTopAppBar:nav', () => {
    drawer.open = !drawer.open;
  });
  const buttonRipple = new MDCRipple(document.querySelector('.mdc-button'));
});


class MyElement extends LitElement {

constructor() {
  super();
  this.foo = 'foo';
  this.whales = 5;
  this.addEventListener('click', async (e) => {
    this.whales++;
    await this.updateComplete;
    this.dispatchEvent(new CustomEvent('whales', {detail: {whales: this.whales}}))
  });
}

static get properties() {
  return {
    foo: {type: String},
    whales: {type: Number}
  };
}

// Render method should return a `TemplateResult` using the provided lit-html `html` tag function
render() {
  return html`
    <style>
      :host {
        display: block;
      }
      :host([hidden]) {
        display: none;
      }
    </style>
    <h4>Foo: ${this.foo}</h4>
    <div>whales: ${'🐳'.repeat(this.whales)}</div>
    <slot></slot>
  `;
}

}
customElements.define('my-element', MyElement);
