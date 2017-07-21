(function() {
  'use strict';

  Polymer({
    is:'som-log-diff',
    properties: {
      tree: {
        value: 'chromium',
        notify: true,
      },
      _diffLines: {
        type: Array,
        default: function () {
        return [];
        },
      },
      key: {
        type: String,
      },
      master: {
        type: String,
        computed: '_computeMaster(key)',
      },
      builder: {
        type: String,
        computed: '_computeBuilder(key)',
      },
      buildNum1: {
        type: String,
        computed: '_computeBuildNum1(key)',
      },
      buildNum2: {
        type: String,
        computed: '_computeBuildNum2(key)',
      },
      url: {
        type: String,
        computed: '_computeURL(key)',
      },
      open: {
        type: Array,
        notify: true,
        computed: '_initializeCollapse(_diffLines)',
      },
    },

    _computeMaster: function(key) {
      let params = key.split('/');
      return params[0];
    },

    _computeBuilder: function(key) {
      let params = key.split('/');
      return params[1];
    },

    _computeBuildNum1: function(key) {
      let params = key.split('/');
      return params[2];
    },

    _computeBuildNum2: function(key) {
      let params = key.split('/');
      return params[3];
    },

    _isDel: function(delta) {
      return delta === 1;
    },

    _isCommon: function(delta) {
      return delta === 0;
    },

    _isAdd: function(delta) {
      return delta === 2;
    },

    _computeURL: function(key) {
      return "/api/v1/logdiff/" + key;
    },

    _defaultOpen: function(payload) {
      let lines = payload.split('\n');
      return lines.length < 10;
    },

    _changeStatus: function(evt) {
      evt.target.nextElementSibling.toggle();
    },

    _initializeCollapse: function(diffLines) {
      var ret = [];
      for (let i = 0; i < diffLines.length; i++) {
        ret.push(false);
      }
      return ret;
    },

    _computeNumLines(payload) {
      return '● Collapse/Expand (' + payload.split('\n').length + ' common lines)';
    }
  });
})();
