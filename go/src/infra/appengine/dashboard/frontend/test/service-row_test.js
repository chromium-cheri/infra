(function() {
  'use strict'

  suite('service-row', function() {
    var	element;
    setup(function() {
//      replace('incident-row').with('fake-incident-row');
      element = fixture('row-test');
      let lastDate = new Date(1498114800000); // 22/06/2017 PTZ
      for (let i = 6; i >= 0; i--) {
        let date = new Date(lastDate);
        date.setDate(lastDate.getDate() - i);
        element.dates.push(date);
      }
      element.incidents = [
        {
          severity: 'RED',
          start_time: '1497693923',
          end_time: '1497787570',
        },{
          severity: 'YELLOW',
          start_time: '1497693923',
          end_time: '1497787570',
        },{
          severity: 'YELLOW',
          start_time: '1497693923',
          end_time: '1497787570',
        },
      ];
    });

    test('test properties are passed', function(done) {
      flush(function() {
        let row = element.shadowRoot.querySelector('span');
        assert.equal(row.querySelectorAll('div').length, 3);
        row.querySelectorAll('div').forEach((incident) => {
          assert.equal(true, true);
        });
        done();
      });
    });



  });
})();
