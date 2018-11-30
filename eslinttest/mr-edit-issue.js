'use strict';

// Match: projectName:localIdFormat
const ISSUE_ID_REGEX = /([A-Za-z]+)?:?(\d+)/;

/**
 * `<mr-edit-issue>`
 *  excerpt
 */
class MrEditIssue extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-edit-issue';
  }

  static get properties() {
    return {
      issue: {
        type: Object,
        statePath: 'issue',
        observer: 'reset',
      },
      issueId: {
        type: Number,
        statePath: 'issueId',
      },
    };
  }

  reset() {
    Polymer.dom(this.root).querySelector('#metadataForm').reset();
  }

  save() {
    const form = Polymer.dom(this.root).querySelector('#metadataForm');
    const data = form.getDelta();
    const message = this._generateMessage(data);

    // Add files to message.
    const loads = form.loadAttachments();
    Promise.all(loads).then((uploads) => {
      if (uploads && uploads.length) {
        message.uploads = uploads;
      }

      if (message.commentContent || message.delta || message.uploads) {
        actionCreator.updateIssue(this.dispatch.bind(this), message);
      }
    }).catch((reason) => {
      console.error('loading file for attachment: ', reason);
    });
  }

}

customElements.define(MrEditIssue.is, MrEditIssue);
