import {LitElement, html} from '@polymer/lit-element/lit-element.js';
import {style} from './mwc-icon-host-css.js';
import './mwc-icon-font.js';

export class ChopsHeader extends LitElement {
  static get properties() {
    return {
      /* String for the title of the application. */
      appTitle: {
        type: String,
        value: 'Chops App',
      },
      /* The home URL for the application. Defaults to '/'. */
      homeUrl: {
        type: String,
        value: '/',
      },
      /* URL for the image location of the application's logo. No logo is
       * shown if this is not specified. */
      logoSrc: String,
    };
  }

  _render() {
    return html`
      <style>
        :host {
          color: var(--chops-header-text-color);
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
          color: var(--chops-header-text-color);
          text-decoration: none;
        }
        a:hover {
          text-decoration: underline;
        }
        #headerTitle {
          font-size: 18px;
          display: flex;
          align-items: center;
          @apply --chops-header-title-theme;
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
          ${logoSrc &&
            html`
              <a href="${homeUrl}">
                <img src="${logoSrc}" alt="${appTitle} Logo" title="${appTitle} Logo" />
              </a>
            `
          }
          <span id="headerTitleText">
            <a id="headerTitleTextMain" href="${homeUrl}">
              ${appTitle}
            </a>
            <small>
              <slot name="subheader"></slot>
            </small>
          </span>
        </div>
      </div>
      <div class="header-section">
        <slot></slot>
      </div>
    `;
  }
}

customElements.define('chops-header', ChopsHeader);
