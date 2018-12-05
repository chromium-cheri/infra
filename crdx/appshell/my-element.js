
import {LitElement, html} from '@polymer/lit-element';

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
