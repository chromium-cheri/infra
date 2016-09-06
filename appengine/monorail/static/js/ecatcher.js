(function(window) {
  'use strict';

  var errBuff = {};
  const THRESHOLD_MS = 2000;

  function throttle(fn) {
    var last, timer;
    return function() {
      var now = Date.now();
      if (last && now < last + THRESHOLD_MS) {
        clearTimeout(timer);
        timer = setTimeout(function() {
          last = now;
          fn.apply();
        }, THRESHOLD_MS);
      } else {
        last = now;
        fn.apply();
      }
    };
  }

  var flushErrs = throttle(function() {
    var xh = XH_XmlHttpCreate();
    var data = 'token=' + CS_env.token + '&errors=' + JSON.stringify(errBuff);
    XH_XmlHttpPOST(xh, '/_/ecatcher.do', data);

    errBuff = {};
  });

  window.addEventListener('error', function(evt) {
    var signature = evt.error.toString();
    if (evt.error instanceof Error) {
      signature += '\n' + evt.error.stack;
    }
    if (!errBuff[signature]) {
      errBuff[signature] = 0;
    }
    errBuff[signature] += 1;
    flushErrs();
  });
})(window);

