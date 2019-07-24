import {LitElement, html, css, customElement} from 'lit-element';
// Web-friendly import path:
import '@chopsui/chops-header/chops-header.js';
import {Example} from './generated/demo_pb';

@customElement('chops-demo-app')
export class Demo extends LitElement {
  static get styles() {
    return css`
      body {
        margin: 0;
        padding: 0;
      }
      chops-header {
        border: 2px solid red;
      }
    `;
  }

  render() {
    const user = this.getUserProto();
    return html`
      <chops-header appTitle="App Title">
      <div slot="before-header">
        [hamburger menu]
      </div>
      <div slot="subheader">
        [Subheader goes here.]
      </div>
      [Main slot of the element. Searchbars and stuff go here.]
      User: ${user.getName()}
    </chops-header>`;
  }

  getUserProto(): Example {
    const ret = new Example();
    ret.setId(123);
    ret.setName('user name');
    return ret;
  }
}
