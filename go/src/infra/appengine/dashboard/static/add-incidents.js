// Copyright 2016 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
(function(window) {
  'use strict';

  var alert = {
    red: 1,
    yellow: 2
  };

  function addIncidents(pageData) {
    renderIncidents(pageData['ChopsServices']);
    renderIncidents(pageData['NonSLAServices']);
  }

  function renderIncidents(services) {
    for (var i = 0; i < services.length; i++) {
      var service = services[i];
      var serviceName = service['Name'];
      for (var j = 0; j < service['Incidents'].length; j++) {
	var incident = service['Incidents'][j];
	var tdClass = 'js-' + serviceName + '-' + incident['StartTime'];
	var dateCell = document.getElementsByClassName(tdClass)[0];
	var img = document.createElement('img');
	img.className = 'light';
	if (incident['Severity'] == alert.red) {
          img.src = '../static/red.png';
	}
	if (incident['Severity'] == alert.yellow) {
          img.src = '../static/yellow.png';
	}
	dateCell.appendChild(img);
      }
    }
  }

  window.__addIncidents = window.__addIncidents || addIncidents;
} )(window);
