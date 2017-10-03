'use strict';

class TsApp extends Polymer.Element {

  static get is() {
    return 'ts-app';
  }

  static get properties() {
    return {
      queryParams: Object,
      route: Object,
      _mainRouteIsActive: Boolean,
      _trees: {
        type: Array,
        value: function() {
          return window.trees;
        },
      },
      _treeViewData: Object,
    };
  }

  _computeTree(trees, treeName) {
    return trees.find((tree) => {
      return tree && tree.name == treeName;
    });
  }
}

customElements.define(TsApp.is, TsApp);
