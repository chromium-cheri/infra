'use strict';
// TODO(benjhayden): Remove the namespace and export getAuthorizationHeaders()
// and getUserEmail() when all clients import this as an ES6 module.
(() => {
  let resolveAuthInitializedPromise;
  const authInitializedPromise = new Promise(resolve => {
    resolveAuthInitializedPromise = resolve;
  });

  const callbackName = 'gapi' + Math.random();
  const gapiScript = document.createElement('script');
  gapiScript.src = 'https://apis.google.com/js/api.js?onload=' + callbackName;
  window[callbackName] = function() {
    gapi.load('auth2', onAuthLoaded);
    delete window[callbackName];
    document.body.removeChild(gapiScript);
  };
  document.body.appendChild(gapiScript);

  function onAuthLoaded() {
    if (!window.gapi || !gapi.auth2) return;
    const auth = gapi.auth2.init({
      client_id: window.AUTH_CLIENT_ID,
      scope: 'email',
    });
    auth.currentUser.listen(user => window.dispatchEvent(
        new CustomEvent('user-update', {detail: {user}})));
    auth.then(
      function onFulfilled() {
        resolveAuthInitializedPromise();
      },
      function onRejected(error) {
        console.error(error);
      }
    );
  }

  const SVG_NS = 'http://www.w3.org/2000/svg';

  /*
  * Usage:
  *  html:
  *   <chops-signin></chops-signin>
  *  js:
  *   window.AUTH_CLIENT_ID = '...';
  *   window.addEventListener('user-update', ...);
  *   const headers = await window.getAuthorizationHeaders();
  */
  class ChopsSignin extends HTMLElement {
    connectedCallback() {
      this.style.cursor = 'pointer';
      this.style.fill = 'red';
      this.style.strokeWidth = 0;
      this.style.width = '20px';
      this.style.height = '20px';
      this.title = 'Signin';
      this.appendChild(this.svg_());
      this.addEventListener('click', e => this.onClick_(e));
      window.addEventListener('user-update', e => this.onUserUpdate_(e));
    }

    svg_() {
      const svg = document.createElementNS(SVG_NS, 'svg');
      const path = document.createElementNS(SVG_NS, 'path');
      // iron-icons account-circle
      path.setAttributeNS(null, 'd', `
        M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm0
        3c1.66 0 3 1.34 3 3s-1.34 3-3 3-3-1.34-3-3 1.34-3 3-3zm0 14.2c-2.5
        0-4.71-1.28-6-3.22.03-1.99 4-3.08 6-3.08 1.99 0 5.97 1.09 6 3.08-1.29
        1.94-3.5 3.22-6 3.22z
      `);
      svg.appendChild(path);
      return svg;
    }

    onUserUpdate_({detail: {user}}) {
      if (user.isSignedIn()) {
        this.title = 'Signout of ' + user.getBasicProfile().getEmail();
        this.style.fill = 'green';
      } else {
        this.title = 'Signin';
        this.style.fill = 'red';
      }
    }

    async onClick_() {
      await authInitializedPromise;
      const auth = gapi.auth2.getAuthInstance();
      if (auth.currentUser.get().isSignedIn()) {
        await auth.signOut();
      } else {
        await auth.signIn();
      }
    }
  }

  customElements.define('chops-signin', ChopsSignin);

  window.getUserEmail = async() => {
    await authInitializedPromise;
    const user = gapi.auth2.getAuthInstance().currentUser.get();
    return user.getBasicProfile().getEmail();
  };

  window.getAuthorizationHeaders = async() => {
    await authInitializedPromise;
    const auth = gapi.auth2.getAuthInstance();
    if (!auth) return [];
    const user = auth.currentUser.get();
    let response = user.getAuthResponse();

    if (response.expires_at === undefined) {
      // The user is not signed in.
      return [];
    }

    if (response.expires_at < new Date()) {
      // The token has expired, so reload it.
      response = await user.reloadAuthResponse();
    }

    return [
      ['Authorization', response.token_type + ' ' + response.access_token],
    ];
  };
})();
