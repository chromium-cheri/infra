'use strict';

class TsAllTrees extends Polymer.Element {

  static get is() {
    return 'ts-all-trees';
  }

  static get properties() {
    return {
      _trees: {
        type: Array,
        value: function() {
          return window.trees;
        },
      },
    };
  }
}

customElements.define(TsAllTrees.is, TsAllTrees);
