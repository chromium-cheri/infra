(function() {
  'use strict';

  Polymer({
    is: 'som-all-status',

    behaviors: [TreeStatusBehavior],

    properties: {
      trees: Object,
      _treesList: {
        type: Array,
        computed: '_computeTreesList(trees)',
      },
    },

    _computeTreesList(trees) {
      return Object.values(trees);
    },
  });
})();
