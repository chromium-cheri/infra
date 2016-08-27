(function(window) {
 'use strict';

  let errBuff = {};
  const threshold = 2000;

  function throttle(fn) {
    let last, timer;
    return function () {
      var now = + new Date();
      if (last && now < last + threshold) {
        clearTimeout(timer);
        timer = setTimeout(function () {
          last = now;
          fn.apply();
        }, threshold);
      } else {
        last = now;
        fn.apply();
      }
    };
  }

  let flushErrs = throttle(function() {
    let body = JSON.stringify(errBuff);
    fetch('/_/ecatcher', {
      method: 'POST',
      body: body
    });
    errBuff = {};
  });

  let handler = function(evt) {
    let signature = evt.error.toString();
    if (evt.error instanceof Error) {
      signature += '\n' + evt.error.stack;
    }
    if (!errBuff[signature]) {
      errBuff[signature] = 0;
    }
    errBuff[signature] += 1;
    flushErrs();
  };

  window.addEventListener('error', handler);
})(window);

