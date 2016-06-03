(function(window, document) {
  let el = document.createElement('link');
  el.rel = 'stylesheet';
  el.href = 'https://fonts.googleapis.com/icon?family=Material+Icons';
  el.addEventListener('load', (e) => { setButtonsVisible(true); });
  document.head.appendChild(el);

  const css = `
    .__crdxFeedbackContainer {
      align-items: center;
      box-sizing: border-box;
      display: flex;
      flex-direction: column;
      position: fixed;
      bottom: 32px;
      right: 24px;
      z-index: 8675309; /* Jenny */
    }
    .__crdxFeedbackButton {
      border-radius: 50%;
      box-shadow: 0 1px 4px rgba(0, 0, 0, .3);
      transition: box-shadow .2s;
    }
    .__crdxFeedbackButton:hover {
      box-shadow: 0 2px 2px rgba(0, 0, 0, .2), 0 6px 10px rgba(0, 0, 0, .3);
    }
    .__crdxFeedbackContainer i::before {
      color: #757575;
      content: 'close';
      display: block;
      font-size: 18px;
      padding: 3px;
    }
    .__crdxFeedbackContainer i {
      background-color: #fff;
      color: #777;
      cursor: pointer;
      width: 24px;
      height: 24px;
    }
    .__crdxFeedbackContainer a::before {
      color: #fff;
      display: block;
      padding: 8px;
      content: 'bug_report';
    }
    .__crdxFeedbackContainer a {
      background-color: #e91e63;
      color: #fff;
      text-decoration: none;
      margin-top: 8px;
      width: 40px;
      height: 40px;
    }
  `;
  el = document.createElement('style');
  el.appendChild(document.createTextNode(css));
  document.head.appendChild(el);

  const container = document.createElement('div');
  container.classList.add('__crdxFeedbackContainer');
  container.style.display = 'none';

  el = document.createElement('i');
  el.classList.add('material-icons', '__crdxFeedbackButton');
  el.addEventListener('click', (e) => { setButtonsVisible(false); });
  container.appendChild(el);

  const mainBtn = document.createElement('a');
  mainBtn.classList.add('material-icons', '__crdxFeedbackButton');
  mainBtn.target = '_blank';
  container.appendChild(mainBtn);

  function setButtonsVisible(visible) {
    container.style.display = visible ? null : 'none';
  }
  document.body.appendChild(container);

  let crdx = window[window.CrDXObject] || {};
  const queue = crdx.q || [];

  crdx = function() {
    crdx[arguments[0]].apply(null, Array.from(arguments).slice(1));
  }

  crdx.setFeedbackButtonBackgroundColor = function(color) {
    mainBtn.style.backgroundColor = color;
  };

  crdx.setFeedbackButtonLink = function(href) {
    mainBtn.href = href;
  };

  queue.forEach((args) => { crdx.apply(null, args); });

  window[window.CrDXObject] = crdx;
})(window, document);
