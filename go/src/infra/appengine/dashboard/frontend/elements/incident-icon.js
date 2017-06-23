(function() {
  'use strict';

  function getDatePosition(incidentUnix, dates) {
    let position;
    let incidentDate = new Date(incidentUnix * 1000);
    let time = incidentDate.getHours();
    dates.forEach((date, i) => {
      if (date.setHours(0, 0, 0) === incidentDate.setHours(0, 0, 0)) {
          position = i / 7;
        position = (position + time / 168) * 100;
      }
    });
    return position;
  }

  class IncidentIcon extends Polymer.Element {
    static get is() {return 'incident-icon'; }

    ready() {
      super.ready();
    }

    static get properties() {
      return {
        _iconStyle: {
          type: String,
          computed: '_computeStyle(incident, dates)',
        },
        _iconColor: {
          type: String,
          computed: '_computeColor(incident)',
        },

        incident: {
          type: Object,
	  value: {start_time: 0, end_time: 0, severity: 'YELLOW'}
        },

        // Array of Date objects
        dates: {
          type: Array,
	  value: [],
        },
      }
    }





    _computeColor(incident) {
      return incident.severity;
    }
    _computeStyle(incident, dates) {
      // All positions are percentages.
      let startPosition = getDatePosition(incident.start_time, dates);
      if (startPosition === undefined) {
        startPosition = 0;
        this.$.left.style.display = 'none';
      }

      let endPosition = getDatePosition(incident.end_time, dates);
      if (endPosition === undefined) {
        endPosition = 100; // TODO(jojwang): Create constant for this.
        this.$.right.style.dispaly = 'none';
      }
      return `width: ${endPosition - startPosition}%; left: ${startPosition}%`;
    }

  }
  customElements.define(IncidentIcon.is, IncidentIcon);

})();
