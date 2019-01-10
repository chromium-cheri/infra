
import {LitElement, html} from '@polymer/lit-element';

class HelpPage extends LitElement {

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
    <h1>Help</h1>
    <div>${this._text}</div>
  `;
}

}
customElements.define('help-page', HelpPage);
