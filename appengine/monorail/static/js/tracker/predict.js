(function(window) {
  'use strict';
   // TODO: make this dynamic so it works on prod too.
   const PREDICT_ENDPOINT =
       'https://predict.monorail-staging.appspot.com/_predict';
   const DEBOUNCE_THRESH_MS = 2000;
   const LOG_ENDPOINT =
       'https://predict.monorail-staging.appspot.com/_log';

  // Simple debouncer to handle text input. Don't try to get suggestions
  // until the user has stopped typing for a few seconds.
  function debounce(func) {
    let timeout;
    return function() {
      let later = function() {
        timeout = null;
        func.apply();
      };
      clearTimeout(timeout);
      timeout = setTimeout(later, DEBOUNCE_THRESH_MS);
    };
  }

  let componentsEl, commentEl, suggestionsEl;

  // The user has clicked on a suggestion, which we assume means they accept
  // it. Add it to the list of components in the input and remvoe the
  // suggestion from the UI. Also remove the whole suggestions element if
  // the list is now empty, and log the accept so we know if it was useful
  // or not.
  function acceptSuggestion(evt) {
    let suggestion = evt.target.textContent;
    let current = componentsEl.value.split(',').map(el => {
      return el.trim();
    }).filter(el => {
      return el != '';
    });
    current.push(suggestion);
    componentsEl.value = current.join(', ');
    suggestionsEl.removeChild(evt.target);
    if (suggestionsEl.childElementCount == 0) {
      suggestionsEl.parentElement.removeChild(suggestionsEl);
    }

    // Log the accept.
    let req = {
      acceptedSuggestion: suggestion,
      issueUrl: window.location.href,
    };
    fetch(LOG_ENDPOINT, {
      // Maybe make this a post request so we can just piggyback off of the
      // request logs. I don't think GAE keeps POST bodies.
      method: 'POST',
      body: JSON.stringify(req)
    }).catch(error => {
      window.console.error('Failed to POST accept log.', error);
    });
  }

  // Update the list of suggested components.
  function updateComponents(resp) {
    componentsEl = document.getElementById('components');
    if (!suggestionsEl) {
      suggestionsEl = document.createElement('div');
    } else {
      // Clear it out.
      while (suggestionsEl.firstChild) {
        suggestionsEl.removeChild(suggestionsEl.firstChild);
      }
    }
    suggestionsEl.textContent = 'Suggested Components:';
    resp.components.forEach(component => {
      let comp = document.createElement('div');
      comp.textContent = component;
      comp.className = 'component-suggestion';
      comp.addEventListener('click', acceptSuggestion);
      suggestionsEl.appendChild(comp);
    });
    componentsEl.parentElement.appendChild(suggestionsEl);
  }

  // Remove before submitting:
  window.updateComponents = updateComponents;

  function gatherTextAndPredict() {
    let textArea = window.document.getElementById('comment');
    let req = {
      comment: textArea.value,
      // TODO: other values?
    };
    fetch(PREDICT_ENDPOINT, {
      method: 'POST',
      body: JSON.stringify(req)
    }).catch(error => {
      window.console.error('Failed to POST predict query.', error);
    }).then(resp => {
      updateSuggestions(res.components);
    });
  }

  window.addEventListener('load', _ => {
    let textArea = window.document.getElementById('comment');
    // TODO: call gatherTextAndPredict here on pageload too, for existing
    // issues that don't have components assigned.
    let safeGatherTextAndPredict = debounce(gatherTextAndPredict);

    // TODO: other events, like what if they paste text in rather than
    // manually typing it.
    textArea.addEventListener('keyup', safeGatherTextAndPredict);
  });
})(window);

