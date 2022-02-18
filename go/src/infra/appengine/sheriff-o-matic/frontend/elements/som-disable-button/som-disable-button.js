'use strict';

class SomDisableButton extends Polymer.Element {
  static get is() {
    return 'som-disable-button';
  }

  static get properties() {
    return {
      bugs: Array,
      _wasPressed: {
        type: Boolean,
        value: false,
      },
    };
  }

  // When the button is clicked, copy a command to the clipboard which will
  // disable the test.
  _handleClick(evt) {
    const testName = evt.model.test.test_name;
    let command = "tools/disable_tests/disable '" + testName + "'";
    if (this.bugs.length === 1) {
      // Add the bug ID if present. Only do it if there's exactly one. If there
      // are more than one we don't know which one to use.
      command += " -b " + this.bugs[0].id;
    }

    navigator.clipboard.writeText(command).then(function() {},
        function(err) {
          console.log(err);
        });

    this._wasPressed = true;
    setTimeout(function() { this._wasPressed = false; }, 2000);
  }
}
