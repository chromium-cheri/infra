
import {LitElement, html} from '@polymer/lit-element';

class BugsPage extends LitElement {

constructor() {
  super();
}

static get properties() {
  return {
    _text: {type: String}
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
    <h1>Bugs</h1>
    <div>${this._text}</div>
  `;
}

}
customElements.define('bugs-page', BugsPage);
