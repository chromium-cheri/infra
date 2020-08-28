// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@material/mwc-checkbox';
import '@material/mwc-fab';
import '@material/mwc-formfield';
import '@material/mwc-select';
import '@material/mwc-textarea';
import '@material/mwc-textfield';

import {Checkbox} from '@material/mwc-checkbox';
import {css, customElement, html, LitElement, property, TemplateResult} from 'lit-element';
import {isEmpty} from 'lodash';
import {connect} from 'pwa-helpers';

import {createRepairRecord} from '../../state/actions';
import {store} from '../../state/store';
import {TYPE_DUT, TYPE_LABSTATION, TYPE_UNKNOWN} from '../constants';

import {CHECKBOX_ACTIONS, CheckboxActionsConfig, DROPDOWN_ACTIONS, DropdownActionsConfig, RepairState, RepairTargetType} from './repair-form-constants';


@customElement('repair-form') export default class RepairForm extends connect
(store)(LitElement) {
  static get styles() {
    return [css`
      :host {
        width: 100%;
        display: flex;
        justify-content: center;
      }

      h1, h2, h3, h4 {
        margin: 0 0 1em 0;
        font-family: Roboto;
        font-weight: 500;
      }

      .form-slot {
        display: flex;
        flex-direction: row;
      }

      .form-title {
        text-align: center;
      }

      .form-subtitle {
        padding: 0.8em 0.5em 0 0;
        width: 20%;
        text-align: right;
      }

      #device-info, #repair-info, #additional-info, #repair-actions, .repair-checkboxes {
        margin-bottom: 1.5em;
        flex: 1;
        display: flex;
        flex-direction: row;
        flex-wrap: wrap;
      }

      #device-info mwc-textfield, .repair-dropdown {
        width: 45%;
        margin: 0 0.8em 0.5em 0;
      }

      #repair-info mwc-textfield {
        width: 90%;
        margin-bottom: 0.5em;
      }

      #repair-info mwc-formfield {
        width: 45%;
      }

      .repair-checkboxes mwc-formfield {
        width: 30%;
      }

      .repair-dropdown mwc-select {
        width: 100%;
      }

      #additional-info mwc-textarea{
        width: 90%;
        margin-top: 1em;
      }

      #additional-info mwc-textfield {
        width: 30%;
        margin: 0 0.8em 0.5em 0;
      }

      mwc-fab {
        position: fixed;
        right: 2em;
        bottom: 2em;
      }
    `];
  }

  @property({type: Boolean}) submitDisabled = false;
  @property({type: String}) hostname = '';
  @property({type: Object}) deviceInfo;
  @property({type: Object}) recordInfo;
  @property({type: Object}) user;

  // Default state of a DeviceManualRepairRecord.
  @property({type: Object}) recordObj;

  stateChanged(state) {
    this.deviceInfo = state.repairRecord.deviceInfo;
    this.recordInfo = state.repairRecord.recordInfo;
    this.user = state.user;
    this.initRecordObject();
  }

  /**
   * Checks the type of the device that is managed in state by this form. It
   * returns a type constant defined in ../constants.
   */
  checkDeviceType(): string {
    if (!this.deviceInfo) return TYPE_UNKNOWN;

    if ('dut' in this.deviceInfo.labConfig) {
      return TYPE_DUT;
    } else if ('labstation' in this.deviceInfo.labConfig) {
      return TYPE_LABSTATION;
    }
    return TYPE_UNKNOWN;
  }

  /**
   * Based on device type, return hostname from deviceInfo. Returns empty string
   * if hostname is not found.
   */
  getHostname(): string {
    if (!this.deviceInfo) return '';

    if (this.checkDeviceType() === TYPE_DUT) {
      return this.deviceInfo.labConfig.dut.hostname;
    } else if (this.checkDeviceType() === TYPE_LABSTATION) {
      return this.deviceInfo.labConfig.labstation.hostname;
    }
    return '';
  }

  /**
   * Based on device type, return target type. Returns RepairTargetType.TYPE_DUT
   * as default.
   */
  getRepairTargetType(): number {
    if (this.checkDeviceType() === TYPE_LABSTATION) {
      return RepairTargetType.TYPE_LABSTATION;
    }
    return RepairTargetType.TYPE_DUT;
  }

  /**
   * Based on whether there is an existing record or not, construct and return
   * the appropriate record object.
   */
  initRecordObject() {
    if (this.deviceInfo && !this.recordInfo) {
      this.recordObj = this.getBaseRecordObj();
    } else if (this.deviceInfo && this.recordInfo) {
      this.recordObj = this.getExistingRecordObj();
    }
  }

  /**
   * Return a base record object. Note that this object does not have the
   * timestamps as they will be created in the backend.
   */
  getBaseRecordObj() {
    return {
      hostname: this.getHostname(),
      asset_tag: this.deviceInfo.labConfig.id.value,
      repair_target_type: this.getRepairTargetType(),
      repair_state: RepairState.STATE_IN_PROGRESS,
      buganizer_bug_url: '',
      chromium_bug_url: '',
      diagnosis: '',
      repair_procedure: '',
      labstation_repair_actions: [],
      servo_repair_actions: [],
      yoshi_repair_actions: [],
      charger_repair_actions: [],
      usb_stick_repair_actions: [],
      cable_repair_actions: [],
      rpm_repair_actions: [],
      dut_repair_actions: [],
      issue_fixed: false,
      replacement_requested: false,
      user_ldap: this.user.profile.$t,
      time_taken: 0,
      additional_comments: '',
    };
  }

  /**
   * Return a record object with existing information filled in as gathered from
   * the backend datastore.
   */
  getExistingRecordObj() {
    return {
      hostname: this.recordInfo.hostname,
      asset_tag: this.recordInfo.asset_tag,
      repair_target_type: this.recordInfo.repair_target_type,
      repair_state: this.recordInfo.repair_state,
      buganizer_bug_url: this.recordInfo.buganizer_bug_url,
      chromium_bug_url: this.recordInfo.chromium_bug_url,
      diagnosis: this.recordInfo.diagnosis,
      repair_procedure: this.recordInfo.repair_procedure,
      labstation_repair_actions: this.recordInfo.labstation_repair_actions,
      servo_repair_actions: this.recordInfo.servo_repair_actions,
      yoshi_repair_actions: this.recordInfo.yoshi_repair_actions,
      charger_repair_actions: this.recordInfo.charger_repair_actions,
      usb_stick_repair_actions: this.recordInfo.usb_stick_repair_actions,
      cable_repair_actions: this.recordInfo.cable_repair_actions,
      rpm_repair_actions: this.recordInfo.rpm_repair_actions,
      dut_repair_actions: this.recordInfo.dut_repair_actions,
      issue_fixed: this.recordInfo.issue_fixed,
      replacement_requested: this.recordInfo.replacement_requested,
      user_ldap: this.recordInfo.user_ldap,
      time_taken: this.recordInfo.time_taken,
      created_time: this.recordInfo.created_time,
      updated_time: this.recordInfo.updated_time,
      completed_time: this.recordInfo.completed_time,
      additional_comments: this.recordInfo.additional_comments,
    };
  }

  /**
   * Returns a dropdown menu of repair actions for a given component.
   *
   * @param configObj Configuration of dropdown actions to be created.
   *     See {@link DropdownActionsConfig} for details of interface.
   * @returns         Lit HTML for the dropdown.
   */
  buildRepairDropdown(configObj: DropdownActionsConfig) {
    const componentName: string = configObj.componentName;
    const stateName: string = configObj.stateName;
    const actionsList: Map<string, number> = configObj.actionList;
    const actionsListHtml: Array<TemplateResult> = [];
    const helperText: string = configObj.helperText || '';
    const idName: string = componentName.toLowerCase().split(/\s/).join('-');


    for (const [key, value] of actionsList.entries()) {
      actionsListHtml.push(html`
        <mwc-list-item
          .name="${stateName}"
          value="${value}"
          @click="${this.handleRepairDropdown}">
          ${key}
        </mwc-list-item>
      `)
    }

    return html`
      <div id="${idName}-repair-actions" class="repair-dropdown">
        <mwc-select
          label="${componentName}"
          helper="${helperText}">
          ${actionsListHtml}
        </mwc-select>
      </div>
    `
  }

  /**
   * Returns a checkboxex of repair actions for a given component.
   *
   * @param configObj Configuration of checkbox actions to be created.
   *     See {@link CheckboxActionsConfig} for details of interface.
   * @returns         Lit HTML for the dropdown.
   */
  buildRepairCheckboxes(configObj: CheckboxActionsConfig) {
    const idName: string = configObj.idName;
    const stateName: string = configObj.stateName;
    const actionsList: Map<string, number> = configObj.actionList;
    const actionsListHtml: Array<TemplateResult> = [];

    for (const [key, value] of actionsList.entries()) {
      actionsListHtml.push(html`
        <mwc-formfield label="${key}">
          <mwc-checkbox
            .name="${stateName}"
            value="${value}"
            @change="${this.handleRepairCheckboxes}">
          </mwc-checkbox>
        </mwc-formfield>
      `)
    }

    return html`
      <div id="${idName}-repair-actions" class="repair-checkboxes">
        ${actionsListHtml}
      </div>
    `
  }

  handleRepairDropdown = (e: InputEvent) =>
      this.recordObj[(<HTMLSelectElement>e.target!).name] =
          [parseInt((<HTMLSelectElement>e.target!).value)];

  // TODO: Remove 0 from checkbox array when submitting payload.
  handleRepairCheckboxes =
      (e: InputEvent) => {
        const t: any = e.target;
        const v: string = t.value;
        const n: string = t.name;

        if (t.checked) {
          this.recordObj[n][v] = parseInt(v);
        } else {
          this.recordObj[n].splice(v, 1);
        }
      }

  handleCheckboxChange = (field: string, e: InputEvent) =>
      this.recordObj[field] = (<Checkbox>e.target!).checked;
  handleIssueFixedChange = (e: InputEvent) =>
      this.handleCheckboxChange('issue_fixed', e);
  handleReplacementRequestedChange = (e: InputEvent) =>
      this.handleCheckboxChange('replacement_requested', e);

  handleFieldChange = (field: string, e: InputEvent) => this.recordObj[field] =
      (<HTMLTextAreaElement>e.target!).value;
  handleBuganizerChange = (e: InputEvent) =>
      this.handleFieldChange('buganizer_bug_url', e);
  handleDiagnosisChange = (e: InputEvent) =>
      this.handleFieldChange('diagnosis', e);
  handleProcedureChange = (e: InputEvent) =>
      this.handleFieldChange('repair_procedure', e);
  handleCommentsChange = (e: InputEvent) =>
      this.handleFieldChange('additional_comments', e);

  /**
   * Return Lit HTML containing the device information.
   */
  displayDeviceInfo() {
    return html`
      <div class="form-slot">
        <h3 class="form-subtitle">Device Info</h3>
        <div id="device-info">
          <mwc-textfield
            disabled
            label="Hostname"
            value="${this.recordObj.hostname}"
          ></mwc-textfield>
          <mwc-textfield
            disabled
            label="Asset Tag / ID"
            value="${this.recordObj.asset_tag}"
          ></mwc-textfield>
          <mwc-textfield
            disabled
            label="Labstation Type"
            value="Same as Labstation Board?"
          ></mwc-textfield>
          <mwc-textfield
            disabled
            label="Model"
            value="${this.deviceInfo.deviceConfig.id.modelId.value}"
          ></mwc-textfield>
          <mwc-textfield
            disabled
            label="Phase"
            value="${this.deviceInfo.manufacturingConfig.devicePhase}"
          ></mwc-textfield>
          <mwc-textfield
            disabled
            label="Board"
            value="Redundant with Model?"
          ></mwc-textfield>
          ${
        this.checkDeviceType() === TYPE_DUT ?
            html`
            <mwc-textfield
            disabled
            label="Servo Asset Tag"
            value="${
                this.deviceInfo.labConfig.dut.peripherals.servo.servoSerial}"
            ></mwc-textfield>
            <mwc-textfield
              disabled
              label="Servo Type"
              value="${
                this.deviceInfo.labConfig.dut.peripherals.servo.servoType}"
            ></mwc-textfield>
            ` :
            null}
        </div>
      </div>
    `;
  }

  /**
   * Return Lit HTML of the main repair form.
   */
  displayForm() {
    return html`
      <div id='repair-form'>
        <h2 class='form-title'>Manual Repair Record for ${
        this.getHostname()}</h2>
        ${this.displayDeviceInfo()}

        <div class="form-slot">
          <h3 class="form-subtitle">Repair Record</h3>
        </div>
        <div class="form-slot">
          <h4 class="form-subtitle">Repair Info</h4>
          <div id="repair-info">
            <mwc-textfield
              label="Buganizer Bug"
              @input="${this.handleBuganizerChange}"
            ></mwc-textfield>
            <mwc-textfield
              label="Diagnosis"
              @input="${this.handleDiagnosisChange}"
            ></mwc-textfield>
            <mwc-textfield
              label="Fix Procedure"
              @input="${this.handleProcedureChange}"
            ></mwc-textfield>
            <mwc-formfield label="Fixed Primary Issue">
              <mwc-checkbox
                @change="${this.handleIssueFixedChange}">
              </mwc-checkbox>
            </mwc-formfield>
            <mwc-formfield label="Replacement Requested">
              <mwc-checkbox
                @change="${this.handleReplacementRequestedChange}">
              </mwc-checkbox>
            </mwc-formfield>
          </div>
        </div>
        <div class="form-slot">
          <h4 class="form-subtitle">Repair Actions</h4>
          <div id="repair-actions">
            ${
        this.buildRepairDropdown(DROPDOWN_ACTIONS.labstation_repair_actions)}
            ${this.buildRepairDropdown(DROPDOWN_ACTIONS.servo_repair_actions)}
            ${this.buildRepairDropdown(DROPDOWN_ACTIONS.yoshi_repair_actions)}
            ${this.buildRepairDropdown(DROPDOWN_ACTIONS.charger_repair_actions)}
            ${
        this.buildRepairDropdown(DROPDOWN_ACTIONS.usb_stick_repair_actions)}
            ${this.buildRepairDropdown(DROPDOWN_ACTIONS.rpm_repair_actions)}
          </div>
        </div>
        <div class="form-slot">
          <h4 class="form-subtitle">Other Cables Repair Actions</h4>
          ${this.buildRepairCheckboxes(CHECKBOX_ACTIONS.cable_repair_actions)}
        </div>
        <div class="form-slot">
          <h4 class="form-subtitle">DUT Repair Actions</h4>
          ${this.buildRepairCheckboxes(CHECKBOX_ACTIONS.dut_repair_actions)}
        </div>
        <div class="form-slot">
          <h4 class="form-subtitle">Additional Info</h4>
          <div id="additional-info">
            <mwc-textfield
              disabled
              label="Technician LDAP"
              value="${this.recordObj.user_ldap}"
            ></mwc-textfield>
            <mwc-textfield
              disabled
              label="Created Time"
              value="${this.recordObj.created_time || ''}"
            ></mwc-textfield>
            <mwc-textfield
              disabled
              label="Updated Time"
              value="${this.recordObj.updated_time || ''}"
            ></mwc-textfield>
            <mwc-textarea
              label="Additional Comments"
              rows=6
              value="${this.recordObj.additional_comments}"
              @input="${this.handleCommentsChange}"
            ></mwc-textarea>
          </div>
        </div>
        <mwc-fab
          extended
          label="${this.recordInfo ? 'Update Record' : 'Create Record'}"
          @click =${this.handleFormSubmission}>
        </mwc-fab>
      </div>`;
  }

  handleFormSubmission(e: MouseEvent) {
    e.preventDefault();
    console.log(this.recordObj);
    store.dispatch(createRepairRecord(this.recordObj, this.user.authHeaders));
  }

  displayError() {
    console.log('No device!');
  }

  render() {
    return html`${
        isEmpty(this.deviceInfo) ? this.displayError() : this.displayForm()}`;
  }
}
