function _getRelativeTime(bugs) {
      var dt = new Date();
      var utcDate = dt.toUTCString();
      for (var i = 0; i < bugs.length; i++) {
        var time = bugs[i].updated;
        var up_year = parseInt(time.substring(0,4));
        var curr_year = parseInt(utcDate.substring(12,16));
        var up_month = parseInt(time.substring(5,7));
        var curr_month = utcDate.substring(8,11);
	var days = 0;
        switch (curr_month) {
          case "Jan":
            curr_month = 1;
            break;
          case "Feb":
            curr_month = 2;
            break;
          case "Mar":
            curr_month = 3;
            break;
          case "Apr":
            curr_month = 4;
            break;
          case "May":
            curr_month = 5;
            break;
          case "Jun":
            curr_month = 6;
            break;
          case "Jul":
            curr_month = 7;
            break;
          case "Aug":
            curr_month = 8;
            break;
          case "Sep":
            curr_month = 9;
            break;
          case "Oct":
            curr_month = 10;
            break;
          case "Nov":
            curr_month = 11;
            break;
          case "Dec":
            curr_month = 12;
        }
        var up_date = parseInt(time.substring(8,10));
        var curr_date = parseInt(utcDate.substring(5,7));
        var up_time = parseInt(time.substring(11,13))*60+parseInt(14,16);
        var curr_time = parseInt(utcDate.substring(17,19))*60+parseInt(20,22);
        var up_days = 365*up_year+30*up_month+up_date;
        var curr_days = 365*curr_year+30*curr_month+curr_date;
        var days = curr_days - up_days;
        var timeDif = curr_time - up_time; 
        if(days > 0) {
          bugs[i].updated = days + "d ago";
        }
        else{
          bugs[i].updated = parseInt(timeDif/60) + "h" + timeDif%60 + "m ago." 
        }
      }
    };
(function() {
  'use strict';

  const UNSET_PRIORITY = Number.MAX_SAFE_INTEGER;

  Polymer({
    is: 'som-bug-queue',

    properties: {
      bugQueueLabel: {
        type: String,
        observer: '_bugQueueLabelChanged',
      },
      bugs: {
        type: Array,
        notify: true,
        computed: '_computeBugs(_bugQueueJson, _uncachedBugsJson)',
      },
      treeDisplayName: String,
      _activeRequests: Object,
      _bugsByPriority: {
        type: Array,
        computed: '_computeBugsByPriority(bugs)',
      },
      _bugQueueJson: {
        type: Object,
        value: null,
      },
      _bugQueueJsonError: {
        type: Object,
        value: null,
      },
      _bugsLoaded: {
        type: Boolean,
        value: false,
      },
      _defaultOpenState: {
        type: Boolean,
        value: true,
      },
      _hideBugQueue: {
        type: Boolean,
        value: true,
        computed: '_computeHideBugQueue(bugQueueLabel)',
      },
      _isTrooperQueue: {
        type: Boolean,
        value: false,
        computed: '_computeIsTrooperQueue(bugQueueLabel)',
      },
      _showNoBugs: {
        type: Boolean,
        value: false,
        computed: '_computeShowNoBugs(bugs, _bugsLoaded, _bugQueueJsonError)',
      },
      _uncachedBugsJson: {
        type: Object,
        value: null,
      },
      _uncachedBugsJsonError: {
        type: Object,
        value: null,
      },
    },

    ready: function() {
      // This is to expose the UNSET_PRIORITY constant for use in unit testing.
      this.UNSET_PRIORITY = UNSET_PRIORITY;
    },

    refresh: function() {
      if (this._hideBugQueue) {
        return;
      }

      if (this._activeRequests) {
        this._activeRequests.forEach((req) => { req.abort(); });
      }

      let requests = [this.$.bugQueueAjax.generateRequest()];
      if (this._isTrooperQueue) {
        requests.push(this.$.uncachedBugsAjax.generateRequest());
      }

      let promises = requests.map((r) => { return r.completes; });

      this._activeRequests = requests;
      Promise.all(promises).then(() => { this._bugsLoaded = true; });
    },

    _bugQueueLabelChanged: function() {
      this._bugQueueJson = null;
      this._bugQueueJsonError = null;

      this._uncachedBugsJson = null;
      this._uncachedBugsJsonError = null;

      this._bugsLoaded = false;

      this.refresh();
    },

    _computeBugs: function(bugQueueJson, uncachedBugsJson) {
      let hasBugJson = bugQueueJson && bugQueueJson.items;
      let hasUncachedJson = uncachedBugsJson && uncachedBugsJson.items;
      if (!hasBugJson && !hasUncachedJson) {
        return [];
      } else if (!hasUncachedJson) {
        return bugQueueJson.items;
      }
      return uncachedBugsJson.items;
    },

    _computeBugsByPriority: function(bugs) {
      _getRelativeTime(bugs);
      let buckets = bugs.reduce((function(obj, b) {
                                  let p = this._computePriority(b);
                                  if (!(p in obj)) {
                                    obj[p] = [b];
                                  } else {
                                    obj[p].push(b);
                                  }
                                  return obj;
                                }).bind(this),
                                {});

      // Flatten the buckets into an array for use in dom-repeat.
      let result = Object.keys(buckets).sort().map(function(key) {
        return {'priority': key, 'bugs': buckets[key]};
      });
      return result;
    },
  
    _computeHideBugQueue: function(bugQueueLabel) {
      // No loading or empty message is shown unless a bug queue exists.
      return !bugQueueLabel || bugQueueLabel === '' ||
             bugQueueLabel === 'Performance-Sheriff-BotHealth';
    },

    _computeIsTrooperQueue: function(bugQueueLabel) {
      return bugQueueLabel === 'infra-troopers';
    },

    _computePriority: function(bug) {
      if (!bug || !bug.labels) {
        return this.UNSET_PRIORITY;
      }
      for (let i in bug.labels) {
        let match = bug.labels[i].match(/^Pri-(\d)$/);
        if (match) {
          let result = parseInt(match[1]);
          return result !== NaN ? result : this.UNSET_PRIORITY;
        }
      }
      return this.UNSET_PRIORITY;
    },

    _computeShowNoBugs: function(bugs, bugsLoaded, error) {
      // Show the "No bugs" message only when the queue is done loading
      return bugsLoaded && this._haveNoBugs(bugs) && this._haveNoErrors(error);
    },

    _filterBugLabels: function(labels, bugQueueLabel) {
      if (!labels) {
        return [];
      }
      return labels.filter((label) => {
        return label.toLowerCase() != bugQueueLabel.toLowerCase() &&
               !label.match(/^Pri-(\d)$/);
      });
    },

    _haveNoBugs: function(bugs) { return !bugs || bugs.length == 0; },

    _haveNoErrors: function(error) { return !error; },

    _priorityText: function(pri) {
      if (this._validPriority(pri)) {
        return `Priority ${pri}`;
      }
      return 'No Priority';
    },

    _showBugsLoading: function(bugsLoaded, error) {
      return !bugsLoaded && this._haveNoErrors(error);
    },

    _validPriority: function(pri) { return pri != this.UNSET_PRIORITY; },

    // Collapsing/expanding priority headers.

    _computeCollapseId: function(pri) { return `collapsePri${pri}`; },

    _computeCollapseIcon: function(opened) {
      return opened ? 'remove' : 'add';
    },

    _collapseAll: function() {
      for (let i = 0; i < this._bugsByPriority.length; i++) {
        let pri = this._bugsByPriority[i].priority;
        let id = this._computeCollapseId(pri);
        let collapse = this.$$('#' + id);

        collapse.opened = false;
        this.$$('#toggleIconPri' + pri).icon =
            this._computeCollapseIcon(collapse.opened);
      }
    },

    _expandAll: function() {
      for (let i = 0; i < this._bugsByPriority.length; i++) {
        let pri = this._bugsByPriority[i].priority;
        let id = this._computeCollapseId(pri);
        let collapse = this.$$('#' + id);

        collapse.opened = true;
        this.$$('#toggleIconPri' + pri).icon =
            this._computeCollapseIcon(collapse.opened);
      }
    },

    _togglePriorityCollapse: function(evt) {
      let i = evt.model.get('index');
      let pri = this._bugsByPriority[i].priority;
      let id = this._computeCollapseId(pri);
      let collapse = this.$$('#' + id);
      if (!collapse) {
        console.error(id + ' is not a valid Id.');
      } else {
        collapse.toggle();

        this.$$('#toggleIconPri' + pri).icon =
            this._computeCollapseIcon(collapse.opened);
      }
    },
  });
})();
