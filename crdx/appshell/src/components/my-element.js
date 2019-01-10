
import {LitElement, html} from '@polymer/lit-element';

class MyElement extends LitElement {

constructor() {
  super();
  this.foo = 'foo';
  this.whales = 5;
}

static get properties() {
  return {
    foo: {type: String},
    whales: {type: Number}
  };
}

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
