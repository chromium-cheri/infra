// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// This is a simple framework for collecting sophisticated metrics in SPAs.
// Metrics are collected in idle callbacks to prevent jank.
// Instrumentation points don't need to import this library, they can use
// `performance.mark()` directly.
// Always append a counter to distinguish between multiple marks with similar
// names. The part of a mark name that stays the same is its `group`. The group
// is used to dispatch handlers.
// Always pass `mark.name` to `performance.measure()`, never `mark.group`.
//
// Instrumentation points:
// import {mark} from 'chops-metrics';
// mark('myButtonClick');
// mark('myFormRender');
// mark('myFormSubmit');
//
// Metrics:
// import {register, measure} from 'chops-metrics';
// register({
//   mark: {
//     myFormRender(mark) {
//       const start = this.findLastMarkOnce('myButtonClick', mark.group);
//       if (!start) return;
//       measure('myFormLoad', start.name, mark.name);
//     },
//
//     myFormSubmit(mark) {
//       const start = this.findLastMarkOnce('myButtonClick', mark.group);
//       if (!start) return;
//       measure('myFormSubmit', start.name, mark.name);
//     },
//
//     _default(mark) {
//       if (mark.group.endsWith('Submit')) {
//         // Handle many similar but different marks the same way.
//       }
//     },
//   },
//   measure: {
//     myFormLoad(measure) {
//       tsmon.formLoadLatency.add(measure.duration);
//     },
//     myFormSubmit(measure) {
//       tsmon.formSubmitLatency.add(measure.duration);
//     },
//   },
// })

const helpers = {
  /* Find the single last mark in the given `group`.
   * If there's no such mark, return `undefined`.
   * If it has already been used for `once`, then return `undefined`;
   * Otherwise, record that the mark has been used for `once` and return it.
   * This helps prevent accidentally re-using start marks in situations where
   * end marks can occur multiple times between start marks.
   */
  findLastMarkOnce(group, once) {
    const marks = performance.getEntries({type: 'mark'}).filter((mark) =>
      mark.group === group);
    const mark = marks[marks.length - 1];
    if (!mark) return undefined;
    if (!mark.once) mark.once = {};
    if (mark.once[once]) return undefined;
    mark.once[once] = true;
    return mark;
  },
};

const GROUP = /(.+)[0-9]+/;
let processedTimestamp;
function process(options) {
  let entries = performance.getEntries();
  if (processedTimestamp) {
    entries = entries.filter((mark) =>
      (mark.startTime + mark.duration) > processedTimestamp);
  }
  if (entries.length === 0) return;

  for (const entry of entries) {
    const handlers = options[entry.entryType];
    if (!handlers) continue;
    entry.group = GROUP.match(entry.name)[1];
    const handler = handlers[entry.group] || handlers._default;
    if (!handler) continue;
    try {
      handler.call(helpers, entry);
    } catch (err) {
      console.error(err);
    }
  }
  processedTimestamp = entries[entries.length - 1].startTime;
}

// Poll performance entries once per minute, waiting for idle periods.
function scheduleProcess(options) {
  setTimeout(() => requestIdleCallback(function() {
    process(options);
    scheduleProcess(options);
  }), 1000 * 60);
}

export function register(options) {
  scheduleProcess(options);
  window.addEventListener('beforeunload', () => process(options));
}

let GUID = 0;
export function mark(group, opt_fields) {
  performance.mark(group + ++GUID)
  if (opt_fields) {
    const entries = performance.getEntriesByName(group + GUID);
    entries[entries.length - 1].fields = opt_fields;
  }
}

export function measure(group, startMarkName, endMarkName, opt_fields) {
  performance.measure(group + ++GUID, startMarkName, endMarkName);
  if (opt_fields) {
    const entries = performance.getEntriesByName(group + GUID);
    entries[entries.length - 1].fields = opt_fields;
  }
}
