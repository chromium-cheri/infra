'use strict';

/**
 * `<mr-inline-editor>`
 *
 * A component for editing bodies of text such as issue descriptions or the
 * survey.
 *
 */
class MrInlineEditor extends Polymer.Element {
  static get is() {
    return 'mr-inline-editor';
  }

  static get properties() {
    return {
      content: {
        type: String,
        notify: true,
      },
      editting: {
        type: Boolean,
        value: false,
      },
      editText: {
        type: String,
        value: 'Edit',
      },
      placeholder: String,
      title: {
        type: String,
        value: 'Edittable content',
      },
    };
  }

  edit() {
    this.editting = true;
    this.$.textContent.focus();
  }

  cancel() {
    this.editting = false;
  }

  save() {
    this.cancel();
    this.content = this.$.textContent.value;
  }
}
customElements.define(MrInlineEditor.is, MrInlineEditor);
