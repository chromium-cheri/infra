(function(window) {
  const StatusURL = 'http://infra-status.appspot.com/current?format=json';
  const ViewURL = 'https://infra-status.appspot.com/';
  const UNKNOWN_DATE = new Date(0);

  /**
   * Placeholder status when we're waiting for an answer.
   */
  let PENDING_TREE_STATUS = {
    isOpen: false,
    generalState: 'unknown',
    message: 'Waiting for tree status...',
    username: 'Pending',
    date: UNKNOWN_DATE,
    url: null
  };

  /**
   */
  function StatusFetcher() {
    this.viewURL = ViewURL;
    this.statusURL = StatusURL;
    this.lastKnownStatus = PENDING_TREE_STATUS;
    this.request = null;
  }


  /**
   * Fetches tree status
   */
  StatusFetcher.prototype.fetch = function () {
    if (this.request) return;

    this.request = new XMLHttpRequest();
    let that = this;
    this.request.onreadystatechange = function() {
      if (this.readyState == 4) {
	console.log('Fetched', that.StatusURL);
	that.request = null;
	that.onFetchCompleted.call(that, this);
      }
    };

    this.request.open('GET', StatusURL, true);
    this.request.send();
  };

  /**
   */
  StatusFetcher.prototype.onFetchCompleted = function(request) {
    let treeStatus;
    if (request.status == 200) {
      try {
	let result = JSON.parse(request.responseText);
	treeStatus = {
	  isOpen: result.can_commit_freely,
          generalState: result.general_state,
          message: result.message,
          username: result.username,
          date: new Date(result.date.replace(' ', 'T'))
	};
      } catch (ex) {
	console.log('Error parsing json: ' + ex);
	treeStatus = {
          isOpen: false,
          generalState: 'unknown',
          message: String(ex),
          username: 'ParseError',
          date: UNKNOWN_DATE
	};
      }
    } else {
      let message = (request.statusText ||
          'Error ' + request.status + ' requesting tree status');
      treeStatus = {
	isOpen: false,
	generalState: 'unknown',
	message: message,
	username: 'RequestError',
	date: UNKNOWN_DATE
      };
    }
    this.lastKnownStatus = treeStatus;
    this.renderStatus();
  }

  StatusFetcher.prototype.renderStatus = function() {
    let statusHeader = document.querySelector('.js-tree');
    let status = this.lastKnownStatus;
    if (status.isOpen) {
      statusHeader.classList.add('tree-open');
    } else {
      statusHeader.classList.add('tree-closed');
    }
    document.querySelector('.js-tree-message').textContent = status.message;
    let treeStatus = 'Tree is ' + status.generalState + '. ';
    treeStatus = treeStatus + status.date + ' ' + status.username + ':';
    document.querySelector('.js-tree-status').textContent = treeStatus;
  }

  window.__StatusFetcher = window.__StatusFetcher || StatusFetcher;
})(window);
