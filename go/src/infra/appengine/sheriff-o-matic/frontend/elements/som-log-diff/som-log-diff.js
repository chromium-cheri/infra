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
        observer: '_diffLinesChanged',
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
    },

    _diffLinesChanged: function() {
      // Look for runs of consecutive -s or +s adjacent to equally long
      // runs of their opposite deltas.
      let diffs = this._diffLines;
      let lastDelta, lastLen, lastDiff;
      diffs.forEach((diff) => {
        let len = diff.Payload.split('\n').length;

        if ((diff.Delta != 0) &&
            (lastDelta != 0) &&
            (diff.Delta != lastDelta) &&
            (len == lastLen)) {
          diff.LineByLine = true;
          if (lastDiff) {
            lastDiff.LineByLine = true;
          }
          this._addLineDiffs(diff, lastDiff);
        } else {
          //if (diff.Delta == 1) {
          //  diff.Payload = '- ' + diff.Payload;
          //} else if (diff.Delta == 2) {
           // diff.Payload = '+ ' + diff.Payload;
         // }
        }
        lastDelta = diff.Delta;
        lastLen = len;
        lastDiff = diff.Delta == 0 ? undefined : diff;
      });
    },

    _addLineDiffs: function(a, b) {
       let aLines = a.Payload.split('\n');
       let bLines = b.Payload.split('\n');
       aLines.forEach((aLine, i) => {
         let bLine = bLines[i];
         if (i > 0) {
           // hack: getting rid of the + and - prefixes since we know they're
           // going to be different.
           aLine = aLine.substr(1);
           bLine = bLine.substr(1);
         }
         let charDiffs = JsDiff.diffChars(aLine, bLine);
         aLine = [{Value: '+ '}];
         bLine = [{Value: '- '}];
         charDiffs.forEach((diff) => {
           if (diff.added) {
             bLine.push({Different: true, Value: diff.value});
           } else if (diff.removed) {
             aLine.push({Different: true, Value: diff.value});
           } else {
             aLine.push({Value: diff.value});
             bLine.push({Value: diff.value});
           }
         });
         aLines[i] = aLine;
         bLines[i] = bLine;
       });
       a.Lines = aLines;
       b.Lines = bLines;
    },

    _classForChunk: function(chunk, delta) {
      let c = chunk.Different ? 'different ' : '';
      return c + this._classForDelta(delta);
    },

    _classForDelta: function(delta) {
      return ['common', 'del', 'add'][delta];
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

    _computeDiffLength: function(payload) {
      return payload.split('\n').length;
    },

    _defaultOpen: function(payload) {
      return this._computeDiffLength(payload) < 10;
    },

    _changeStatus: function(evt) {
      evt.target.nextElementSibling.toggle();
    },

    _computeButtonText: function(payload) {
      return '● Collapse/Expand (' + this._computeDiffLength(payload) + ' common lines)';
    },
  });
})();
