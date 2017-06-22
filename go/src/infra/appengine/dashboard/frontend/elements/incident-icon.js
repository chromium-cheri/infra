(function() {
  'use strict';
  class IncidentIcon extends Polymer.Element {
    static get is() {return 'incident-icon'; }

    static get properties() {
      return {
        incident: {
          type: Object,
        },
	// Array of Date objects
        dates: {
          type: Array,
        },
        icon-style {
          type: Object,
          computed: '_computeStyle(incident, dates)',
        },
	icon-color {
	  type: String,
	  computed: function() {return incident.severity; },
	}
      }
    }

    _computeStyle(incident, dates) {
      // All positions are percentages.
      let startPosition = _getDatePosition(incident.start_time, dates);
      if (startPosition === undefined) {
	startPosition = 0;
	this.$.js-left.style.display = 'none';
      }

      let endPosition = _getDatePosition(incident.end_time, dates);
      if (endPosition === undefined) {
	endPosition = 100; // TODO(jojwang): Create constant for this.
	this.$.js-right.style.dispaly = 'none';
      }
      return `width: ${endPosition - startPosition}%; left: ${startPosition}%`;
    }
    _getDatePosition(incidentUnix, dates) {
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
  }
  customElements.define(IncidentIcon.is, IncidentIcon);
})();
