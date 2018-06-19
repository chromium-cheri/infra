'use strict';

import { PolymerElement, html } from '@polymer/polymer/polymer-element.js';
import '@polymer/iron-ajax/iron-ajax.js'

class TriciumRun extends PolymerElement {

  static get properties() {
    return {
      runId: String,
      jsonContent: String
    };
  }

  ready() {
    super.ready();
    this._refreshData();
  }

  _refreshData() {
    this.$.ajax.body = JSON.stringify({runId: this.runId});
    this.$.ajax.generateRequest();
  }

  _showProgress(event) {
    this.content = JSON.stringify(event.target.lastResponse, null, 2);
  }

  _showError(event) {
    this.content = event.detail.error;
  }

  static get template() {
    return html`
      <iron-ajax
        id="ajax"
        url="/prpc/tricium.Tricium/Progress"
        method="POST"
        content-type="application/json"
        accept="json"
        json-prefix=")]}'"
        on-response="_showResponse"
        on-error="_showError"
        handle-as="json"
        last-response="{{ajaxResponse}}">
      </iron-ajax>
      run content
      <pre>[[content]]</pre>
    `;
  }
}

customElements.define('tricium-run', TriciumRun);
