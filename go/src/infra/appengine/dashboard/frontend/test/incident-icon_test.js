(function() {
  'use strict';

  suite('incident-icon', function() {
    let element;
    setup(function() {
      element = fixture('icon');
      let lastDate = new Date(1498089600000); // 22/06/2017 GMT
      for (i = 6; i >= 0; i--) {
        let date = new Date(lastDate);
        date.setDate(lastDate.getDate() - 6);
        elements.dates.push(date);
      }
    });

    test('incident within time range', function() {
      setup(function() {
	element.incident = {severity: "RED",
			    start_time: "1497668723", // 17/06/2017 3:05:23 GMT
			    end_time: "1497762370",} // 18/06/2017 5:6:10 GMT
      });
      assert.equal(element.$.js-left.classList, "left RED");
    }
  });
})();
