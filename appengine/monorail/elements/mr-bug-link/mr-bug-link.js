'use strict';

/**
 * `<mr-bug-link>`
 *
 * Displays a link to a bug.
 *
 */
class MrBugLink extends Polymer.Element {
  static get is() {
    return 'mr-bug-link';
  }

  static get properties() {
    return {
      issue: Object,
      isClosed: {
        type: Boolean,
        reflectToAttribute: true,
      },
      projectName: String,
    };
  }

  _hideProjectName(main, local) {
    if (!main || !local) return true;
    return main.toLowerCase() === local.toLowerCase();
  }
}
customElements.define(MrBugLink.is, MrBugLink);
