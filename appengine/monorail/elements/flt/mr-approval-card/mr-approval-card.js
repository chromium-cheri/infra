'use strict';

const STATUS_CLASS_MAP = {
  'NotSet': 'status-notset',
  'NeedsReview': 'status-pending',
  'NA': 'status-notset',
  'ReviewRequested': 'status-pending',
  'ReviewStarted': 'status-pending',
  'NeedInfo': 'status-pending',
  'Approved': 'status-approved',
  'NotApproved': 'status-rejected',
};

const CLASS_ICON_MAP = {
  'status-notset': 'remove',
  'status-pending': 'autorenew',
  'status-approved': 'done',
  'status-rejected': 'close',
};

const LINE_SEPARATOR = /\r?\n/;

/**
 * `<mr-approval-card>` ....
 *
 * This element shows a card for a single approval.
 *
 */
class MrApprovalCard extends Polymer.Element {
  static get is() {
    return 'mr-approval-card';
  }

  ready() {
    super.ready();
  }

  static get properties() {
    return {
      title: String,
      approvalComments: Array,
      survey: String,
      surveyTemplate: String,
      urls: Array,
      labels: Array,
      users: Array,
      class: {
        type: String,
        reflectToAttribute: true,
        computed: '_computeClass(_status)',
      },
      opened: {
        type: Boolean,
        reflectToAttribute: true,
        value: false,
      },
      _status: {
        type: String,
        computed: '_computeStatus(labels)',
      },
      _statusIcon: {
        type: String,
        computed: '_computeStatusIcon(class)',
      },
      _surveyLines: {
        type: Array,
        value: [],
        computed: '_computeSurveyLines(surveyTemplate, survey)',
      },
    };
  }

  editData() {
    this.$.editDialog.open();
  }

  toggleCard(evt) {
    let path = evt.path;
    if (path.some((el) => el.classList && el.classList.contains('no-toggle'))) {
      return;
    }
    this.opened = !this.opened;
  }

  _computeClass(status) {
    return STATUS_CLASS_MAP[status];
  }

  _computeStatus(labels) {
    let status = labels.find((l) => (l.name === 'Status'));
    return status.values[0];
  }

  _computeStatusIcon(cl) {
    return CLASS_ICON_MAP[cl];
  }

  _computeSurveyLines(template, survey) {
    let templateMap = {};
    template.trim().split(LINE_SEPARATOR).forEach((line) => {
      line = line.trim();
      templateMap[line] = true;
    });
    const surveyLines = survey.trim().split(LINE_SEPARATOR);
    return surveyLines.map((line) => {
      line = line.trim();
      let res = {text: line, bold: false};
      if (line in templateMap) {
        res.bold = true;
      }
      return res;
    });
  }
}
customElements.define(MrApprovalCard.is, MrApprovalCard);
