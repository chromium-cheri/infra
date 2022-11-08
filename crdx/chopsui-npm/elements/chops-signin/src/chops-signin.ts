// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { LitElement, html, svg, css } from 'lit-element';
import * as jose from 'jose';

export interface AuthorizationHeader {
  Authorization?: string;
}

/**
 * `chops-signin` is a web component that manages signing into services using
 * client-side OAuth via gapi.auth2. chops-signin visually indicates whether the
 * user is signed in using either an icon or the user's profile picture. The
 * signin or signout flow is initiated when the user clicks on this component.
 * This component does not require Polymer, but if you are using Polymer, see
 * chops-signin-aware.
 *
 * Usage:
 *  html:
 *   <chops-signin client-id=""...""></chops-signin>
 *  js:
 *   import * as signin from '@chopsui/chops-signin';
 *   window.addEventListener('user-update', ...);
 *   const headers = await signin.getAuthorizationHeaders();
 */
export class ChopsSignin extends LitElement {
  errorMsg?: string;
  clientId = '';
  profile?: Profile;

  constructor() {
    super();
    this._onUserUpdate = this._onUserUpdate.bind(this);
    console.log('local chops-signin');
  }

  connectedCallback() {
    super.connectedCallback();
    this.addEventListener('click', this._onClick.bind(this));
    window.addEventListener('user-update', this._onUserUpdate);
    this.clientIdChanged();
  }

  disconnectedCallback() {
    window.removeEventListener('user-update', this._onUserUpdate);
  }

  static get styles() {
    return css`
      :host {
        --chops-signin-size: 32px;
        fill: var(--chops-signin-fill-color, red);
        cursor: pointer;
        stroke-width: 0;
        width: var(--chops-signin-size);
        height: var(--chops-signin-size);
      }
      img {
        height: var(--chops-signin-size);
        border-radius: 50%;
        overflow: hidden;
      }
      svg {
        width: var(--chops-signin-size);
        height: var(--chops-signin-size);
      }
    `;
  }

  render() {
    const profile = getUserProfileSync();
    return html`
      ${this.errorMsg
        ? html`
            <div class="error">Error: ${this.errorMsg}</div>
          `
        : html`
            ${!profile
              ? this._icon
              : profile.getImageUrl()
              ? html`
                  <img
                    title="Sign out of ${profile.getEmail()}"
                    src="${profile.getImageUrl()}"
                  />
                `
              : this._icon}
          `}
    `;
  }

  static get properties() {
    return {
      profile: {
        type: Object,
      },
      clientId: {
        attribute: 'client-id',
        type: String,
      },
    };
  }

  clientIdChanged() {
    if (this.clientId) {
      delete this.errorMsg;
      init(this.clientId);
    } else {
      this.errorMsg = 'No client-id attribute set';
    }
  }

  attributeChangedCallback(
    name: string,
    oldval: string | null,
    newval: string | null
  ) {
    super.attributeChangedCallback(name, oldval, newval);
    if (name === 'client-id') {
      this.clientIdChanged();
    }
  }

  get _icon() {
    return svg`<svg viewBox="0 0 24 24">
      <path
        d="M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0
        3c1.66 0 3 1.34 3 3s-1.34 3-3 3-3-1.34-3-3 1.34-3 3-3zm0 14.2c-2.5
        0-4.71-1.28-6-3.22.03-1.99 4-3.08 6-3.08 1.99 0 5.97 1.09 6 3.08-1.29
        1.94-3.5 3.22-6 3.22z"></path>
    </svg>`;
  }

  _onUserUpdate() {
    this.profile = getUserProfileSync();
    if (this.profile) {
      this.setAttribute('title', 'Sign out of Google');
    } else {
      this.setAttribute('title', 'Sign in with Google');
    }
  }

  _onClick() {
    return gsiClientLoadedPromise.then(() => {
      if (decodedCredentials) {
        google.accounts.id.revoke(decodedCredentials.email, () => {
          console.log('consent revoked');
        });
      }
    });
  }

  deprecated_onClick() {
    return gsiClientLoadedPromise
      .then(() => {
        const auth = gapi.auth2.getAuthInstance();
        if (auth.currentUser.get().isSignedIn()) {
          return auth.signOut();
        } else {
          return auth.signIn();
        }
      })
      .catch(err => {
        window.console.error(err);
      });
  }
}

// This check is for unit tests, which fail with '"chops-signin" has
// already been used with this registry` errors.
if (!customElements.get('chops-signin')) {
  customElements.define('chops-signin', ChopsSignin);
}

let resolveGSIClientLoadedPromise: () => void;
export const gsiClientLoadedPromise = new Promise<void>(resolve => {
  resolveGSIClientLoadedPromise = resolve;
});

export function getTokenClientAsync(): Promise<google.accounts.oauth2.TokenClient> {
  return gsiClientLoadedPromise.then(() => {
    return tokenClient;
  });
}

// TODO(andrewjc): Rename? Used in CSA
export function getAuthorizationHeadersSync(): AuthorizationHeader | undefined {
  if (!tokenClient) {
    console.log('getAuthorizationHeadersSync: no tokenClient');
    return {};
  }
  if (!tokenResponse || !tokenResponse.access_token) {
    console.log('getAuthorizationHeadersSync: no tokenResponse');
    tokenClient.requestAccessToken();
    return {}
  }
  console.log('getAuthorizationHeadersSync: have tokenResponse');
  return {
    Authorization: tokenResponse.token_type + ' ' + tokenResponse.access_token,
  };
}

interface Profile {
  email: string;
  getEmail: Function;
  getImageUrl: Function;
}
/**
 * TODO(andrewjc): rename?
 * TODO(andrewjc): docstring
 * Returns a "user profile", a legacy object used for this interface. This was 
 * @returns ?Profile
 */
export function getUserProfileSync(): Profile | undefined {
  if (!decodedCredentials) return undefined;
  const legacyProfile = {
    email: decodedCredentials['email'],
    getEmail: function () {
      return this.email;
    },
    getImageUrl: function () {
      return decodedCredentials['picture'];
    },
  }
  return legacyProfile;
}

// // This async version waits for google.accounts.id to finish initializing before
// // getting the profile.
// export function getUserProfileAsync(): Promise< Profile | undefined > {
//   return gsiClientLoadedPromise.then(getUserProfileSync);
// }

// const RELOAD_EARLY_S = 600
// let reloadTimerId: number | undefined;

// export function getAuthorizationHeaders(): Promise<AuthorizationHeader> {
//   return getTokenClientAsync()
//     .then(client => {
//       if (!client) return {};
//       await client.requestAccessToken()
//       if (!tokenResponse || !tokenResponse.access_token) return {};
//       return {
//         Authorization: tokenResponse['token_type'] + ' ' + tokenResponse.access_token,
//       };
//     });
// }

// export function reloadAuthorizationHeaders() {
//   reloadTimerId = undefined;
//   getAuthorizationHeaders().then(headers => {
//     window.dispatchEvent(
//       new CustomEvent('authorization-headers-reloaded', { detail: { headers } })
//     );
//   });
// }

let decodedCredentials;
let tokenClient: google.accounts.oauth2.TokenClient;
let tokenResponse: { access_token: string; token_type: string; };

export function init(
  clientId: string,
  loadLibraries?: string[],  // TODO(andrewjc): Remove? Not sure if we use this
  extraScopes?: string[]
) {
  const gsiScript = document.createElement('script');
  gsiScript.src = 'https://accounts.google.com/gsi/client';
  gsiScript.async = true;
  gsiScript.defer = true;
  gsiScript.onload = handleLoad;
  // TODO(andrewjc): Add a call to remove the script
  document.head.appendChild(gsiScript);

  function handleLoad() {
    console.log('handling gsi script load');
    console.log('clientId: ', clientId);
    console.log('loadLibraries: ', loadLibraries);
    console.log('extraScopes: ', extraScopes);

    // // Provides "profile"
    google.accounts.id.initialize({
      auto_select: true,
      client_id: clientId,
      callback: handleCredentialResponse,
    });
    google.accounts.id.prompt();

    // https://developers.google.com/identity/gsi/web/guides/overview#separated_authentication_and_authorization_moments
    // Separated authentication and authorization
    // Once we have the credentials response, we'll eventually need to
    // https://developers.google.com/identity/oauth2/web/guides/overview
    // Access the tokens when needed

    resolveGSIClientLoadedPromise();
  }

  function handleCredentialResponse(response) {
    console.log('credential response: ', response);
    decodedCredentials = jose.decodeJwt(response.credential);
    console.log('decodedCredentials ', decodedCredentials);

    // // Use when we notice that there is extra scope?
    let scopes = 'email profile';
    if (extraScopes && extraScopes.length > 0) {
      scopes += ' ' + extraScopes.join(' ');
    }
    // TODO(andrewjc): CONTINUE HERE
    // is there a way to automatically get new token?
    // maybe hint?
    tokenClient = google.accounts.oauth2.initTokenClient({
      client_id: clientId,
      scope: scopes,
      hint: decodedCredentials.email,
      prompt: '',
      callback: handleTokenResponse,
    });
    // TODO(andrewjc): Delete? May not need this
    tokenClient.requestAccessToken();
    window.dispatchEvent(new CustomEvent('user-update'));
  }

  function handleTokenResponse(response) {
    console.log('oauth2 tokenClient response', response);
    tokenResponse = response;
    // const headers = tokenResponse.token_type + ' ' + tokenResponse.access_token;
    // window.dispatchEvent(
    //   new CustomEvent('authorization-headers-reloaded', { detail: { headers } })
    // );
    window.dispatchEvent(new CustomEvent('authorization-headers-reloaded'));
    window.dispatchEvent(new CustomEvent('user-update'));
  }
}

// export function deprecatedInit(
//   clientId: string,
//   loadLibraries?: string[],
//   extraScopes?: string[]
// ) {
//   const callbackName = 'gapi' + clientId;
//   const gapiScript = document.createElement('script');
//   gapiScript.src = 'https://apis.google.com/js/api.js?onload=' + callbackName;

//   // TODO: see about moving the script element during disconnectedCallback.
//   function removeScript() {
//     document.head.removeChild(gapiScript);
//   }

//   window[callbackName] = () => {
//     gapi = window.gapi;
//     let libraries = 'auth2';
//     if (loadLibraries && loadLibraries.length > 0) {
//       libraries += ':' + loadLibraries.join(':');
//     }
//     window.gapi.load(libraries, onAuthLoaded);
//     delete window[callbackName];
//     removeScript();
//   };
//   gapiScript.onerror = removeScript;
//   document.head.appendChild(gapiScript);

//   function onAuthLoaded() {
//     if (!window.gapi || !gapi.auth2) return;
//     if (!document.body) {
//       window.addEventListener('load', onAuthLoaded);
//       return;
//     }
//     let scopes = 'email';
//     if (extraScopes && extraScopes.length > 0) {
//       scopes += ' ' + extraScopes.join(' ');
//     }
//     const auth = window.gapi.auth2.init({
//       client_id: clientId,
//       scope: scopes,
//     });
//     auth.currentUser.listen(user => {
//       window.dispatchEvent(
//         new CustomEvent('user-update', { detail: { user } })
//       );
//       // Start the cycle of setting the reload timer.
//       getAuthorizationHeaders();
//     });
//     auth.then(
//       function onFulfilled() {
//         resolveGSIClientLoadedPromise();
//       },
//       function onRejected(error) {
//         window.console.error(error);
//       }
//     );
//   }
// }
