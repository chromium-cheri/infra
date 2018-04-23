'use strict';

class ReduxExampleApp extends ReduxMixin(Polymer.Element) {

  static get is() {
    return 'redux-example-app';
  }

  static get properties() {
    return {
      title: String,
      message: {
        type: String,
        // Selectors are pure functions
        statePath: function(state) {
          return 'Message from Redux: ' + state.message;
        }
      },
      selectedUsers: {
        type: Array,
        statePath: function(state) {
          // If you don't clone, the polymer databinding will
          // mutate the state object's selectedUsers array. 
          return state.selectedUsers.slice(0);
        }
      },
      suggestedUsers: {
        type: Array,
        statePath: function(state) {
          return state.suggestedUsers.slice(0);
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
      updateSelectedUsers(users) {
        return {
          type: 'UPDATE_SELECTED_USERS',
          users
        }
      }
    }
  }

  _buttonClicked(evt) {
    this.dispatch('updateMessage', 'This is MAGIC!');
  }

  _selectUsers(evt) {
    if (evt.detail.path != "selectedUsers.length") {
      // we get notified here on selectedUsers.length too,
      // which can cause duplicate dispatches.
     return;
    }
    this.dispatch('updateSelectedUsers', evt.target.selectedUsers);
  }
}

customElements.define(ReduxExampleApp.is, ReduxExampleApp);
