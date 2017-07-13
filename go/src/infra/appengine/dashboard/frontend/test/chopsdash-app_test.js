'use strict';

  suite('chospdash-app', function() {
    let	element;
    let	server;
    const responseHeaders = {
      json: {'Content-Type': 'application/json'}
    };
    setup(function() {
      element =	fixture('chopsdash');
      element.latestDateTs = 1499886608; // 12/07/2017 12:10:08PM PTZ
      server = sinon.fakeServer.create();
      server.respondWith(
	  'POST',
	  '/prpc/dashboard.ChopsServiceStatus/GetAllServicesData',
	  [
	    200,
	    responseHeaders.json,
	    ")]}'" + '{' +
		'"services":[], ' +
		'"nonslaServices":[' +
		'{"name":"Commit-Queue",' +
		'"incidents":[{' +
		'"id":"0.keug6ersqamz","startTime":"1499627408",' +
		'"endTime":"1499668208","severity":"YELLOW"}]}' +
		']}'
	  ]);
    });
    teardown(function() {
      server.restore();
    });

    test('test simple', function(done) {
      element.$.ajax.generateRequest();
      server.respond();

      flush(function () {

	done();
      });
    });
  });
