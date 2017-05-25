// Copyright 2017 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
(function(window) {
  'use strict';


  function addPrevNext(dateCenterUTC) {
    let dateCenterLocal = new Date(dateCenterUTC);
    let tsPrev = getTimeStamps(dateCenterLocal, -7);
    let tsNext;
    if (!sameDay(dateCenterLocal, new Date())) {
      tsNext = getTimeStamps(dateCenterLocal, 7);
    }

    document.querySelectorAll('.js-nav-links').forEach(footer => {
      let older = document.createElement('span');
      let link = document.createElement('a');
      link.textContent = 'Older';
      link.href = `?upto=${tsPrev}`;
      older.appendChild(link);
      footer.appendChild(older);

      console.log(tsNext);
      if (tsNext !== undefined) {
	let newer = document.createElement('span');
	let link = document.createElement('a');
	link.textContent = 'Newer';
	link.href = `?upto=${tsNext}`;
	newer.appendChild(link);
	footer.appendChild(newer);
      }
    });
  }

  function getTimeStamps(baseDate, dif) {
    let date = new Date();
    date.setDate(baseDate.getDate() + dif);
    if (date > new Date()) {
      date = new Date();
    }
    date.setHours(23, 59, 59, 0);
    return date.getTime() / 1000;
  }

  function sameDay(d1, d2) {
    console.log(d1);
    console.log(d2);
    return d1.getFullYear() === d2.getFullYear() &&
    d1.getMonth() === d2.getMonth() &&
    d1.getDate() === d2.getDate();
  }

  window.__addPrevNext = window.__addPrevNext || addPrevNext;
})(window);
