'use strict';

const MAX_ATTEMPTS = 10;
const CHROMIUM_PREFIX = "chromium%2Fsrc~master~";

const gerritHost = 'https://gerrit-review.googlesource.com';

class SomTestExpectations extends Polymer.Element {

  static get is() {
    return 'som-test-expectations';
  }

  static get properties() {
    return {
      editedTestName: {
        type: String,
        value: '',
        observer: '_editedTestNameChanged',
      },
      _testExpectationsJson: {
        type: Array,
        value: [],
        observer: '_testExpectationsJsonChanged',
      },
      _testExpectationsJsonError: {
        type: Object,
        value: null,
      },
      _testExpectationsLoaded: {
        type: Boolean,
        value: false,
      },
      _changeListId: {
        type: String,
        value: '',
      },
      _statusMessage: {
        type: String,
        value: '',
      },
      _requestedModifiers: {
        type: Array,
        value: [],
      },
      _reqeustedExpectations: {
        type: Array,
        value: [],
      }
    };
  }

  ready() {
    super.ready();

    this.refresh();
  }

  refresh() {
    let promises = [this.$.testExpectationsAjax.generateRequest().completes];
    Promise.all(promises).then(
        (response) => {
          this._testExpectationsLoaded = true;
        },
        (error) => {
          console.error(error);
        });
  }

  _editedTestNameChanged(testName) {
    if (testName && this._testExpectationsJson) {
      this._openEditor(testName);
    }

    let url = new URL(window.location.href);
    this._requestedModifiers = url.searchParams.getAll('modifiers');
    this._requestedExpectations = url.searchParams.getAll('expectations');
  }

  _testExpectationsJsonChanged(json) {
    if (this.editedTestName && json) {
      this._openEditor(this.editedTestName);
    }
  }

  _onActiveItemChanged(evt) {
    this.$.grid.expandedItems = [evt.detail.value];
  }

  _showTestExpectationsLoading(testExpectationsLoaded, error) {
    return !testExpectationsLoaded && this._haveNoErrors(error);
  }

  _haveNoErrors(error) {
    return !error;
  }

  _shortFileName(fn) {
    if (!fn)
      return '';
    let parts = fn.split('/');
    return parts.pop();
  }

  async _onCreateChangeCL(evt) {
    let expectation = this._testExpectationsJson.find((t) => {
      return t.TestName == this.$.editExpectationForm.expectation.TestName;
    }, this) || {};

    Object.assign(expectation, evt.detail.newValue);
    let formData = {
      TestName: expectation.TestName,
      Expectations: expectation.Expectations,
      Modifiers: expectation.Modifiers,
      Bugs: expectation.Bugs,
      XsrfToken: window.xsrfToken,
    };

    fetch('/api/v1/testexpectation', {
      method: 'POST',
      credentials: 'same-origin',
      body: JSON.stringify(formData),
    }).then((resp) => {
      if (resp.ok) {
        resp.json().then((body) => {
            this.$.editDialog.toggle();
            this.$.changeListStatusDialog.toggle();
            this._errorMessage = '';
            this._statusMessage = '';
            this._createCL(body, formData);
        });
      } else {
        // TODO: indicate failure in the dialog.
        window.console.error('Non-OK response for updating expectation', resp);
      }
    }).catch((error) => {
      window.console.error('Failed to update layout expectation: ', error);
      this.$.editDialog.toggle();
    });
  }

  async _createCL(changes, changeInfo) {
    let changeInput = {
      // https://gerrit-review.googlesource.com/Documentation/rest-api-changes.html#change-input
      project: 'src/chromium',
      branch: 'master',
      subject: 'update ' + changeInfo.TestName + ' expectations',
      status: 'DRAFT',
      topic: ''
    };

    try {
      const createChange = await fetch(gerritHost + '/changes/', {
        method: 'POST',
        credentials: 'include',
        body: JSON.stringify(changeInput),
        mode: 'cors'
      });
      let changeInfo = await createChange.body.json();
      console.log('createChange resp:', changeInfo);

      // TODO: make multiple edits in parallel and join them.
      for (let fileName in changes) {
        let contents = changes[fileName];
        let path = '/changes/' + changeInfo.change_id + '/edit/' +
          encodeURIComponent(fileName);
        try {
          const changeFileContent = await fetch(gerritHost + path, {
            method: 'PUT',
            credentials: 'include',
            body: contents,
            mode: 'cors'
          });
          let changeFileResp = await changeFileContent.body.json();
          console.log('changeFileResp:', changeFileResp);
        } catch (err) {
          this._reportError('Error changing ' + fileName + ': ' +err);
        }
      }

      try {
        let path = '/changes/' + changeInfo.change_id + '/edit:publish';
        let publishChange = await fetch(gerritHost + path, {
          method: 'POST',
          credentials: 'include',
          body: JSON.stringify({notify: "NONE"}),
          mode: 'cors'
        });
      } catch (err) {
        this._reportError('Error publishing change: ' + err);
      }
    } catch (err) {
      console.error('Error creating change: ', err);
      this._reportError('Error creating channge: '+ err);
    }
  }

  _reportError(msg) {
    this._errorMessage = msg;
    this._statusMessage = '';
    this.$.progress.hidden = true;
  }

  _countdown(delay) {
    if (delay > 0) {
      this._statusMessage =
        `Working... Checking again in ${delay} seconds.`;
      // Cancel existing _countdownTask?
      this._countdownTask = Polymer.Async.timeOut.after(1000).run(
         this._countdown.bind(this, delay - 1));
    }
   }

  _onCancelChangeCL(evt) {
    this.editedTestName = '';
    this.$.editDialog.toggle();
  }

  _onStartEdit(evt) {
      this.editedTestName = evt.target.value;
  }

  _openEditor(testName) {
    if (!this._testExpectationsJson ||
        !this._testExpectationsJson.length > 0) {
      return;
    }
    let expectation = this._testExpectationsJson.find((t) => {
      return t.TestName == testName;
    }) || {};

    if (!expectation.TestName) { // We are creating a new expectation.
      expectation.TestName = testName;
    }

    // Union the existing modifiers with the additional requested modifiers.
    let mods = new Set(expectation.Modifiers);
    for (let m of this._requestedModifiers) {
      mods.add(m);
    }
    expectation.Modifiers = [];
    for (let m of mods.values()) {
      expectation.Modifiers.push(m);
    }

    // Union the existing results with the additional requested results.
    let exps = new Set(expectation.Expectations);
    for (let m of this._requestedExpectations) {
      exps.add(m);
    }
    expectation.Expectations = [];
    for (let e of exps.values()) {
      expectation.Expectations.push(e);
    }

    this.$.editExpectationForm.set('expectation', expectation);
    this.$.editDialog.toggle();
  }

  _cancelPollingTask(evt) {
    if (this._pollingTask) {
      Polymer.Async.timeOut.cancel(this._pollingTask);
    }
    if (this._countdownTask) {
      Polymer.Async.timeOut.cancel(this._countdownTask);
    }
  }
}

customElements.define(SomTestExpectations.is, SomTestExpectations);
