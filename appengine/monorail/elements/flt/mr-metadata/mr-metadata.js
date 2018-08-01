'use strict';

/**
 * `<mr-metadata>`
 *
 * Generalized metadata for either approvals or issues.
 *
 */
class MrMetadata extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-metadata';
  }

  static get properties() {
    return {
      approvalStatus: String,
      approvers: Array,
      setter: Object,
      cc: Array,
      components: Array,
      fieldDefs: Array,
      fieldValues: Array,
      issueStatus: String,
      blockedOn: Array,
      blocking: Array,
      owner: Object,
      projectName: {
        type: String,
        statePath: 'projectName',
      },
      _fieldValues: {
        type: Object,
        computed: '_computeFieldValues(fieldValues)',
      },
    };
  }

  _computeFieldValues(fields) {
    return computeFunction.computeFieldValues(fields);
  }

  _valuesForDef(fieldDef, fieldValues) {
    if (!(fieldDef.fieldRef.fieldName in fieldValues)) return [];
    return fieldValues[fieldDef.fieldRef.fieldName].values;
  }
}

customElements.define(MrMetadata.is, MrMetadata);
