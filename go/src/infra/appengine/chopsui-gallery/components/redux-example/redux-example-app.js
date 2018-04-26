'use strict';

class ReduxExampleApp extends ReduxMixin(Polymer.Element) {

  static get is() {
    return 'redux-example-app';
  }

  static get properties() {
    return {
      title: String,
      message: {
        type: Object,
        statePath: function(state) {
          return state.message;
        }
      },
      userSelection: {
        type: Object,
        statePath: function(state) {
          return state.userSelection;
        }
      }
    };
  }

  static get actions() {
    return {
      updateMessage(message) {
        return {
          type: 'UPDATE_MESSAGE',
          message
        }
      },
      updateMessageStarted() {
        return {
          type: 'UPDATE_MESSAGE_STARTED'
        }
      },
      updateMessageFailure(errorMessage) {
        return {
          type: 'UPDATE_MESSAGE_FAILURE',
          errorMessage
        }
      },
      updateMessageSuccess(message) {
        return {
          type: 'UPDATE_MESSAGE_SUCCESS',
          message: message + ' (updated at ' + new Date() + ')'
        }
      },
      updateSelectedUsers(splice) {
        return {
          type: 'UPDATE_SELECTED_USERS',
          splice
        }
      }
    }
  }

  _buttonClicked(evt) {
    this.dispatch('updateMessage', 'This is MAGIC!');
  }

  _asyncButtonClicked(evt) {
    this.dispatch('updateMessageStarted');
    setTimeout(() => {
      this.dispatch('updateMessageSuccess', 'This is async MAGIC!');
    }, 2000);
  }

  _asyncWithErrorButtonClicked(evt) {
    this.dispatch('updateMessageStarted');
    setTimeout(() => {
      this.dispatch('updateMessageFailure', 'network error');
    }, 2000);
  }

 
  _selectUsers(evt) {
    // Polymer handles array mutations differently than object or
    // primitive properties. The event detail path will include the
    // '.splices' suffix which is an array of deltas. This is pretty much
    // exactly what we want to dispatch in Redux actions.
    if (evt.detail.path == 'selectedUsers.splices') {
      evt.detail.value.indexSplices.forEach((splice) => {
        this.dispatch('updateSelectedUsers', splice);
      });
    }
  }

  connectedCallback() {
    super.connectedCallback();
    const state = this.getState();
    console.log('state', state);
  }
}

customElements.define(ReduxExampleApp.is, ReduxExampleApp);
