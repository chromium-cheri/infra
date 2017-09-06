'use strict';

class SomTreeStatusView extends Polymer.mixinBehaviors(
    [TreeStatusBehavior], Polymer.Element) {

  static get is() {
    return 'som-tree-status-view';
  }

  static get properties() {
    return {
      statusLimit: {
        type: Number,
        value: 25,
      },
      tree: {
        type: Object,
        observer: 'refresh',
      },
      _hasError: {
        type: Boolean,
        computed: '_computeHasError(_hasStatusApp, _statusError)',
        value: false,
      },
      _hasStatusApp: {
        type: Boolean,
        computed: 'hasStatusApp(tree.name)',
      },
      _latestStatus: {
        type: Object,
        computed: '_computeLatestStatus(_statusList)',
      },
      _statusError: Object,
      _statusList: Array,
      _statusUrl: {
        type: String,
        computed: 'getStatusApp(tree.name)',
      },
    };
  }

  refresh() {
    if (!this._hasStatusApp) {
      return;
    }
    this.$.treeStatusAjax.generateRequest();
  }

  _computeHasError(hasStatusApp, error) {
    return hasStatusApp && !!error && Object.keys(error).length > 0;
  }

  _computeLatestStatus(statusList) {
    if (!statusList || !statusList.length) return;
    return statusList[0];
  }

  // Processing JSON data for display
  _computeEmail(json) {
    if (!json || !json.username) {
      return '';
    }
    return json.username;
  }

  _computeStatus(json) {
    if (!json) {
      return '';
    }
    return json.general_state;
  }

  _computeMessage(json) {
    if (!json || !json.message) {
      return 'Unknown';
    }
    return json.message;
  }

  _computeTime(json) {
    if (!json || !json.date) {
      return 'Unknown';
    }
    return moment.tz(json.date, 'Atlantic/Reykjavik').format('ddd, DD MMM hh:mm');
  }

  _computeUsername(json) {
    if (!json || !json.username) return;
    let email = json.username;
    let cutoff = email.indexOf('@');
    if (cutoff < 0) {
      return 'Unknown';
    }
    return email.substring(0, cutoff);
  }
}

customElements.define(SomTreeStatusView.is, SomTreeStatusView);
