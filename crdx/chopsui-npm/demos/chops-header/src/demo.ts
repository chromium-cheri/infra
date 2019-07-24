import {LitElement, html, css, customElement} from 'lit-element';
// Web-friendly import path:
import '@chopsui/chops-header/chops-header.js';

@customElement('chops-header-demo' as any)
export class Demo extends LitElement {
  static get styles() {
    return css`
      body {
        margin: 0;
        padding: 0;
    }`;
  }

  render() {
    return html`
      <chops-header appTitle="App Title" logoSrc="logo.png">
      <div slot="before-header">
        This is where the hamburger menu goes.
      </div>
      <div slot="subheader">
        Subheader
      </div>
      Main slot of the element. Searchbars and stuff go here.
    </chops-header>`;
  }
}
