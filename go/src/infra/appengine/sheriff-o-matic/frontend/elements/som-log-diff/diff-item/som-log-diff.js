(function() {
    'use strict';

    Polymer({
        is:'som-log-diff',
        properties: {
            tree: {
                value: 'chromium',
                notify:true,
            },
            url: {
                //computed: '_computeUrl(tree)',
                value: '/api/v1/logdiff/chromium',
            },
            _diffLines: {
                type: Array,
                default: function () {
                    return [];
                },
            },
        },

        isDel: function(num) {
            return num === 1;
        },

        isCommon: function(num) {
            return num === 0;
        },

        isAdd: function (num) {
            return num === 2;
        },

        _computeAdd: function(payload) {
            return '+ ' + payload;
        },

        _computeDel: function(payload) {
            return '- ' + payload;
        },


        // _computeUrl: function(tree) {
        //     return ['/api/v1', tree].join('/');
        //  },
    });
})();
