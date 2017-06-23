(function() {
  'use strict';

  suite('incident-icon', function() {
    var element;
    setup(function(){
      element = fixture('icon-test');
      element.dates = [];
      let lastDate = new Date(1498114800000); // 22/06/2017 PTZ
      for (let i = 6; i >= 0; i--) {
        let date = new Date(lastDate);
        date.setDate(lastDate.getDate() - i);
        element.dates.push(date);
      }
    });

    test('incident within time range', function() {
      element.incident = {severity: 'RED',
                          start_time: '1497693923', // 17/06/2017 3:05:23 PTZ
                          end_time: '1497787570',}; // 18/06/2017 5:6:10 PTZ
      flush(function () {
          assert.equal(element._iconColor, 'RED');
        assert.isOk(element._iconStyle);
        assert.equal(element.$.jsLeft.classList, 'left RED', 'left color');
        assert.equal(element.$.jsRight.classList, 'right RED', 'right color');

      });
    });

    test('incident exceeds dashboard range', function() {
      element.incident = {severity: 'YELLOW',
                          start_time: '1497573492', // 15/06/2017 17:38:12 PTZ
                          end_time: '1498264692',}; // 23/06/2017 17:38:12 PTZ
      flush(function () {
        assert.equal(element._iconColor, 'YELLOW');
        assert.equal(element._iconStyle, 'width: 100%; left: 0%');
        assert.equal(element.$.jsLeft.classList, 'left YELLOW', 'left color');
        assert.equal(
	    element.$.jsRight.classList, 'right YELLOW', 'right color');
        assert.equal(element.$.jsLeft.style.display, 'none', 'check left');
        assert.equal(element.$.jsRight.style.display, 'none', 'check right');
      });
    });
  });
})();
