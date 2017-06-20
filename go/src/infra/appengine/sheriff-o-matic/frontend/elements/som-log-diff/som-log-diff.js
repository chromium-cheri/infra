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
                type: String,
                computed: '_computeURL(master, builder, log1, log2)'
            },
            _diffLines: {
                type: Array,
                default: function () {
                    return [];
                },
            },
            master: {
                type: String,
            },
            builder: {
                type: String,
            },
            log1: {
                type: Number,
            },
            log2: {
                type: Number,
            },
        },

        isDel: function(delta) {
            return delta === 1;
        },

        isCommon: function(delta) {
            return delta === 0;
        },

        isAdd: function (delta) {
            return delta === 2;
        },

        _computeAdd: function(payload) {
            return '+ ' + payload;
        },

        _computeDel: function(payload) {
            return '- ' + payload;
        },

        _computeURL: function(master, build, log1, log2) {
            return '/api/v1/logdiff/' + master + '/' + build + '/' + log1 + '/' + log2;
        }
    });
})();
