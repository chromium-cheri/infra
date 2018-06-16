'use strict';

import { PolymerElement, html } from '@polymer/polymer/polymer-element.js';

class TriciumHeader extends PolymerElement {

  static get properties() {
    return {
      /* String for the title of the application. */
      appTitle: {
        type: String,
        value: 'Tricium',
      },
      /* The home URL for the application. Defaults to '/'. */
      homeUrl: {
        type: String,
        value: '/',
      },
      /* URL for the image location of the application's logo. No logo is
       * shown if this is not specified. */
      logoSrc: String,
      value: ''
    };
  }

  static get template() {
    return html`
      <style>
        :host {
          box-sizing: border-box;
          background: hsl(221, 67%, 92%);
          font-size: 14px;
          width: 100%;
          height: 50px;
          display: flex;
          flex-direction: row;
          justify-content: space-between;
          align-items: center;
          z-index: 100;
        }
        a {
          text-decoration: none;
        }
        a:hover {
          text-decoration: underline;
        }
        #headerTitle {
          font-size: 18px;
          display: flex;
          align-items: center;
        }
        #headerTitle img {
          height: 32px;
          width: 32px;
          font-size: 10px;
          overflow: hidden;
          margin: 0;
        }
        #headerTitle small {
          font-size: 14px;
        }
        #headerTitleText {
          display: flex;
          align-items: baseline;
        }
        #headerTitleTextMain {
          padding: 0 8px;
        }
        .header-section {
          padding: 0.5em 16px;
          display: flex;
          align-items: center;
        }
        @media (max-width: 840px) {
        .header-section {
          font-size: 0.8em;
          min-width: 10%;
          text-align: left;
          }
        }
      </style>
      <div class="header-section">
        <slot name="before-header"></slot>
        <div id="headerTitle">
          <template is="dom-if" if="[[logoSrc]]">
            <a href="/">
              <img src$="[[logoSrc]]" alt$="[[appTitle]] Logo" title$="[[appTitle]] Logo" />
            </a>
          </template>
          <span id="headerTitleText">
            <a id="headerTitleTextMain" href="/">
              [[appTitle]]
            </a>
            <small>
              <slot name="subheader"></slot>
            </small>
          </span>
        </div>
      </div>
    `;
  }
}

customElements.define('tricium-header', TriciumHeader);
