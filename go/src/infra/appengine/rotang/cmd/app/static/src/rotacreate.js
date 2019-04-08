import {LitElement, html} from '@polymer/lit-element';
import {unsafeHTML} from 'lit-html/directives/unsafe-html.js';
import {DateTime, Duration} from 'luxon';
import * as constants from './constants';

const RotaConfig = {
  fromAttribute: (value) => {
    let result;
    try {
      result = JSON.parse(value);
    } catch (x) {
      result = value;
      console.warn(`Could not JSON.parse value ${value}`);
    }
    return result;
  },
};

class RotaCreate extends LitElement {
  static get properties() {
    return {
      config: {type: RotaConfig},
      generators: {type: RotaConfig},
      modifiers: {type: RotaConfig},
      members: {},
      shifts: {},
      showAddMember: {},
      showAddShift: {},
      memberEditIdx: {},
      updateState: {},
    };
  }

  constructor() {
    super();
    this.showAddMember = false;
    this.showAddShift = false;
    this.modify = true;
    this.configFixed = false;
  }

  rotaConfig() {
    if (this.configFixed) {
      return html`
    <table
      class"mdl-data-table mdl-js-data-table
        mdl-data-table--selectable mdl-shadow--2dp">
      <tbody>
        <div class="mdl-textfield mdl-js-textfield">
          <tr>
            <td>
              Rotation Name:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input
                  class="mdl-textfield__input" type="text" id="name" name="Name"
                  value="${this.config.Cfg.Config.Name}"
                required>
                  <small>
                    <i>changing this will make a copy of the rota</i>
                    </small>
                </div>
            </td>
          </tr>
          <tr>
            <td>
              Description:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <textarea id="description" class="mdl-textfield__input"
                  type="text" cols="40" rows="4"
                >${this.config.Cfg.Config.Description}</textarea>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Calendar:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input" type="text"
                  id="calendar" name="Calendar"
                  value="${this.config.Cfg.Config.Calendar}">
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Owners:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input"
                  type="text" id="owners" name="Owners"
                  value="${this.config.Cfg.Config.Owners}"
                required>
                  <small><i> comma separated</i></small>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Expiration:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input" type="number"
                  id="expiration" name="Expiration"
                  value="${this.config.Cfg.Config.Expiration}"
                required>
                  <small>
                    <i>
                      Number of shifts remaining before generating new shifts
                    </i>
                  </small>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Shifts To Schedule:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input" type="number"
                  id="shiftsToSchedule" name="ShiftsToSchedule"
                  value=
                    "${this.config.Cfg.Config.ShiftsToSchedule}"
                required>
              </div>
            </td>
          </tr>
          <tr>
              <td>
                Email Subject Template:
              </td>
              <td>
                <div class="mdl-textfield mdl-js-textfield">
                  <textarea id="emailSubjectTemplate"
                    class="mdl-textfield__input"cols="40" rows="2"
                    name="EmailSubjectTemplate"
                    >${this.config.Cfg.Config.Email.Subject}</textarea>
                </div>
              </td>
            </tr>
            <tr>
              <td>
                Email Body Template:
              </td>
              <td>
                <div class="mdl-textfield mdl-js-textfield">
                  <textarea id="emailBodyTemplate"
                    class"mdl-textfield__input" cols="40" rows="8"
                    name="EmailBodyTemplate"
                    >${this.config.Cfg.Config.Email.Body}</textarea>
                </div>
              </td>
          </tr>
          <tr>
            <td>
              Email Days Before Notify:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input"
                  pattern="-?[0-9]*(\.[0-9]+)?" id="emailNotify"
                  type="number"  name="EmailNotify"
                  value=
                    "${this.config.Cfg.Config.Email.DaysBeforeNotify}"
                required>
                <span class="mdl-textfield__error">Input is not a number!</span>
              </div>
            </td>
          </tr>
        </div>
        <tr>
          <td>
            Email Notify Enable:
          </td>
          <td>
          <label
            class="mdl-checkbox mdl-js-checkbox
              mdl-js-ripple-effect" for="emailEnable">
            ${this.config.Cfg.Config.Email.Enabled ?
    html`<input class="mdl-checkbox__input" id="emailEnable"
                type="checkbox" checked>`
    : html`<input class="mdl-checkbox__input" id="emailEnable"
            type="checkbox">`}
          </label>
          </td>
        </tr>
      </tbody>
    </table>
  `;
    }
    return html`
    <table class"mdl-data-table mdl-js-data-table
      mdl-data-table--selectable mdl-shadow--2dp">
      <tbody>
        <div class="mdl-textfield mdl-js-textfield">
          <tr>
            <td>
              Rotation Name:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input"
                  type="text" id="name" name="Name"
                required>
                  <small>
                    <i>
                      changing this will make a copy of the rota
                    </i>
                  </small>
                </div>
            </td>
          </tr>
          <tr>
            <td>
              Description:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <textarea id="description" class="mdl-textfield__input"
                  type="text" cols="40" rows="4"
                ></textarea>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Calendar:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input" type="text"
                  id="calendar" name="Calendar"
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Owners:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input
                  class="mdl-textfield__input"
                  type="text" id="owners" name="Owners"
                required>
                  <small><i> comma separated</i></small>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Expiration:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input"
                  type="number" id="expiration" name="Expiration"
                required>
                  <small>
                    <i>
                      Number of shifts remaining before generating new shifts
                    </i>
                  </small>
              </div>
            </td>
          </tr>
          <tr>
            <td>
              Shifts To Schedule:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input" type="number"
                  id="shiftsToSchedule" name="ShiftsToSchedule"
                required>
              </div>
            </td>
          </tr>
          <tr>
              <td>
                Email Subject Template:
              </td>
              <td>
                <div class="mdl-textfield mdl-js-textfield">
                  <textarea id="emailSubjectTemplate"
                    class="mdl-textfield__input"cols="40" rows="2"
                    name="EmailSubjectTemplate"
                    ></textarea>
                </div>
              </td>
            </tr>
            <tr>
              <td>
                Email Body Template:
              </td>
              <td>
                <div class="mdl-textfield mdl-js-textfield">
                  <textarea id="emailBodyTemplate"
                    class"mdl-textfield__input" cols="40" rows="8"
                    name="EmailBodyTemplate"
                    ></textarea>
                </div>
              </td>
          </tr>
          <tr>
            <td>
              Email Days Before Notify:
            </td>
            <td>
              <div class="mdl-textfield mdl-js-textfield">
                <input class="mdl-textfield__input"
                pattern="-?[0-9]*(\.[0-9]+)?"
                id="emailNotify" type="number"  name="EmailNotify"
                required>
                <span class="mdl-textfield__error">Input is not a number!</span>
              </div>
            </td>
          </tr>
        </div>
        <tr>
          <td>
            Email Notify Enable:
          </td>
          <td>
          <label class="mdl-checkbox mdl-js-checkbox mdl-js-ripple-effect"
            for="emailEnable">
            <input class="mdl-checkbox__input" id="emailEnable" type="checkbox">
          </label>
          </td>
        </tr>
      </tbody>
    </table>
  `;
  }

  rmMember(idx) {
    this.members = this.members.slice(0, idx)
      .concat(this.members.slice(idx+1));
    this.requestUpdate();
  }

  addMember() {
    if (!this.members) {
      this.members = [];
    }
    this.members = [...this.members, {
      Name: this.shadowRoot.getElementById('memberName').value,
      Email: this.shadowRoot.getElementById('memberEmail').value,
      Shift: this.shadowRoot.getElementById('memberShift').value,
      TZ: this.shadowRoot.getElementById('memberTZ').value,
    }];
    this.showAddMember = false;
  }

  editMember(idx) {
    this.members[idx].Name =
      this.shadowRoot.getElementById('editMemberName').value;
    this.members[idx].Shift =
      this.shadowRoot.getElementById('editMemberShift').value;
    this.members[idx].TZ =
      this.shadowRoot.getElementById('editMemberTZ').value;
    this.memberEditIdx = {};
  }

  getMember(idx) {
    if (this.memberEditIdx != idx) {
      return html`
        <td>${this.members[idx].Name}</td>
        <td>${this.members[idx].Email}</td>
        <td>${this.members[idx].Shift}</td>
        <td>${this.members[idx].TZ}</td>
        <td>
          <button class="mdl-button mdl-js-button
            mdl-button--fab mdl-js-ripple-effect"
            type="button" @click=${() => {
    this.memberEditIdx = idx;
  }}
            style="width: 30px; height: 30px; min-width: initial;">
              <i class="material-icons">edit</small>
          </button>
        </td>
        <td>
          <button
            class="mdl-button mdl-js-button
              mdl-button--fab mdl-js-ripple-effect"
            type="button" @click=${() => this.rmMember(idx)}
            style="width: 30px; height: 30px; min-width: initial;">
            <i class="material-icons">remove</i>
          </button>
        </td>
      `;
    }
    return html`
      <td>
        <input type="text" id="editMemberName"
          value="${this.members[idx].Name}">
      </td>
      <td>
          ${this.members[idx].Email}
      </td>
      <td>
        <div
          class="mdl-textfield mdl-js-textfield mdl-textfield--floating-label">
          <select class="mdl-textfield__input" id="editMemberShift">
            <option value="${this.members[idx].Shift}">
              ${this.members[idx].Shift}
            </option>
            ${this.shifts.map((s) => html`
              <option value="${s.Name}">${s.Name}</option>
            `)}
          </select>
        </div>
      </td>
      <td>
        <div
          class="mdl-textfield mdl-js-textfield mdl-textfield--floating-label">
          <select class="mdl-textfield__input" id="editMemberTZ">
            <option value="${this.members[idx].TZ}">
              ${this.members[idx].TZ}
            </option>
            ${constants.TimeZones.map((z) => html`
              <option value="${z.name}">${z.description}</option>
            `)}
          ${this.members[idx].TZ}
          </select>
        </div>
      </td>
      <td>
        <button
          class="mdl-button mdl-js-button
            mdl-button--raised mdl-js-ripple-effect"
          type="button" @click=${() => this.editMember(idx)}>
          <small>&#x2714;</small>
        </button>
      </td>
    `;
  }

  memberConfig() {
    if (!this.shifts) {
      return html`<i><b><small>add some shifts</small></b></i>`;
    }
    if (!this.members) {
      return this.addMemberForm();
    }

    return html`
      <table class"mdl-data-table mdl-js-data-table mdl-shadow--2dp">
        <thead>
          <th align="left">Name</th>
          <th align="left">Email</th>
          <th align="left">Shift</th>
          <th>TZ</th>
        </thead>
        <tbody>
            ${this.members.map((m, idx) => html`
              <tr>
                ${this.getMember(idx)}
              </tr>
            `)}
        </tbody>
      </table>
      <br>
      ${this.addMemberForm()}
    `;
  }

  addMemberForm() {
    const addMemberForm = html`
      <div class="mdl-textfield mdl-js-textfield">
        Name: <input class="mdl-textfield__input" type="text" id="memberName">
      </div>
      <div class="mdl-textfield mdl-js-textfield">
        Email: <input class="mdl-textfield__input"
          type="email" id="memberEmail">
      </div>
      <div class="mdl-textfield mdl-js-textfield">
      Shift:
        <select class="mdl-textfield__input" id="memberShift">
          ${this.shifts && this.shifts.map((s) => html`
            <option value="${s.Name}">${s.Name}</option>
          `)}
        </select>
      </div>
      <div class="mdl-textfield mdl-js-textfield">
        TZ: <select class="mdl-textfield__input" id="memberTZ">
          ${constants.TimeZones.map((z) => html`
            <option value="${z.name}">${z.description}</option>
          `)}
        </select>
      </div>
      <button
        class="mdl-button mdl-js-button mdl-button--fab
          mdl-button--raised mdl-js-ripple-effect"
        type="button" @click=${() => this.addMember()}
        style="width: 30px; height: 30px; min-width: initial;">
        <i class="material-icons">add</i>
      </button>
    `;
    if (this.showAddMember) {
      return addMemberForm;
    }
    return html`
      <button
        class="mdl-button mdl-js-button mdl-button--fab
          mdl-button--raised mdl-js-ripple-effect mdl-button--colored"
        href="#!" @click="${() => {
    this.showAddMember = true;
  }}">
    <i class="material-icons">add</i>
  </button>
    `;
  }

  rmShift(idx) {
    this.shifts = this.shifts.slice(0, idx)
      .concat(this.shifts.slice(idx+1));
    this.requestUpdate();
  }

  addShift() {
    if (!this.shifts) {
      this.shifts = [];
    }
    this.shifts = [...this.shifts, {
      Name: this.shadowRoot.getElementById('shiftName').value,
      Duration: this.shadowRoot.getElementById('shiftDuration').value,
    }];
    this.showAddShift = false;
  }

  shiftsList() {
    if (!this.shifts) {
      return this.addShiftForm();
    }
    return html`
      <table
        class"mdl-data-table mdl-js-data-table
          mdl-data-table--selectable mdl-shadow--2dp">
        <thead>
          <th align="left">Name</th>
          <th align="left">Duration</th>
        </thead>
        <tbody>
          ${this.shifts.map((s, idx) => html`
            <tr>
              <td>${s.Name}</td>
              <td>${s.Duration}</td>
              <td>
                <button
                  class="mdl-button mdl-js-button mdl-button--fab
                    mdl-js-ripple-effect" type="button"
                  @click=${() => this.rmShift(idx)}
                  style="width: 30px; height: 30px; min-width: initial;">
                  <i class="material-icons">remove</i>
                </button>
              </td>
              ${this.handleAllDay()}
            </tr>
          `)}
        </tbody>
      </table>
      <br>
      ${this.addShiftForm()}
    `;
  }

  handleAllDay() {
    if (!this.shifts ||
      this.shifts.length != 1 ||
      this.shifts[0].Duration != 24) {
      return html``;
    }
    if (!this.config) {
      return html`<td><input id=fullDay type="checkbox"> AllDayEvents</td>`;
    }
    return html`<td>${this.config.Cfg.Config.Shifts.FullDayEvents ?
      html`<input id="fullDay" type="checkbox" checked>` :
      html`<input id="fullDay" type="checkbox">`} AllDayEvents
    </td>`;
  }

  addShiftForm() {
    const addShiftForm = html`
      <div class="mdl-textfield mdl-js-textfield">
        Name: <input class="mdl-textfield__input" type="text" id="shiftName">
      </div>
      <div class="mdl-textfield mdl-js-textfield">
        Duration: <input
                    class="mdl-textfield__input" pattern="-?[0-9]*(\.[0-9]+)?"
                    type="number" id="shiftDuration">
      </div>
      <button
        class="mdl-button mdl-js-button mdl-button--fab
          mdl-button--raised mdl-js-ripple-effect"
        type="button" @click=${() => this.addShift()}
        style="width: 30px; height: 30px; min-width: initial;">
        <i class="material-icons">add</i>
      </button>
    `;
    if (this.showAddShift) {
      return addShiftForm;
    }
    return html`
      <button
        class="mdl-button mdl-js-button mdl-button--fab
          mdl-button--raised mdl-js-ripple-effect mdl-button--colored"
        href="#!" @click="${() => {
    this.showAddShift = true;
  }}">
    <i class="material-icons">add</i>
  </button>
    `;
  }

  fillGenerators() {
    if (!this.configFixed) {
      return html`
      <div class="mdl-textfield mdl-js-textfield mdl-textfield--floating-label">
        <select class="mdl-textfield__input"
          id="shiftGenerator" name="generator">
          ${this.generators && this.generators.map((g) => html`
            <option value="${g}" title="${g}">${g}</option>
            `)}
        </select>
      </div>
      `;
    }
    return html`
    <div class="mdl-textfield mdl-js-textfield mdl-textfield--floating-label">
      <select class="mdl-textfield__input" id="shiftGenerator" name="generator">
          <option value="${this.config.Cfg.Config.Shifts.Generator}">
          ${this.config.Cfg.Config.Shifts.Generator}</option>
        ${this.generators && this.generators.map((g) => html`
          <option value="${g}" title="${g}">${g}</option>
          `)}
      </select>
    </div>
    `;
  }

  fillModifiers() {
    if (!this.modifiers) {
      return;
    }
    if (!this.configFixed) {
      const res = this.modifiers.map((mod, i) => {
        const name = html`<small>${mod}</small><br>`;
        return html`
        <label
          class="mdl-checkbox mdl-js-checkbox mdl-js-ripple-effect"
          for="modifier-${i}">
          <input class="mdl-checkbox__input"
            type="checkbox" name="${mod}" value="${mod}"
          id="modifier-${i}">${name}
        </label>`;
      });
      return res;
    }
    const res = this.modifiers.map((mod, i) => {
      const name = html`<small>${mod}</small><br>`;
      if (this.config.Cfg.Config.Shifts.Modifiers &&
        this.config.Cfg.Config.Shifts.Modifiers.indexOf(mod) != -1) {
        return html`
        <label class="mdl-checkbox mdl-js-checkbox mdl-js-ripple-effect"
          for="modifier-${i}">
          <input class="mdl-checkbox__input" type="checkbox"
            name="${mod}" value="${mod}"
            id="modifier-${i}" checked>${name}
        </label>`;
      }
      return html`<input type="checkbox" name="${mod}" value="${mod}"
        id="modifier-${i}">${name}`;
    });
    return res;
  }

  shiftConfig() {
    return html`
      <table
        class"mdl-data-table mdl-js-data-table
          mdl-data-table--selectable mdl-shadow--2dp">
        <tbody>
          <tr>
            <td>
              StartTime:
            </td>
            <td>
                <input type="time"  id="shiftStart" name="shiftStart"
                  value=
                    "${this.configFixed &&
                        this.config.Cfg.Config.Shifts.StartTime}"
                style="border: none;" required>
              <small><i> MTV time</i></small>
            </td>
          </tr>
          <tr>
            <div
              class="mdl-textfield mdl-js-textfield
                mdl-textfield--floating-label">
              <td>
                Length:
              </td>
              <td>
                <input class="mdl-textfield__input"
                  type="number" id="shiftLength" name="shiftLength"
                  pattern="-?[0-9]*(\.[0-9]+)?"
                  value=
                    "${this.configFixed &&
                      this.config.Cfg.Config.Shifts.Length}"
                required>
                <small><i> Shift length in days</i></small>
              </td>
            </tr>
            <tr>
              <td>
                Skip:
              </td>
              <td>
                <input class="mdl-textfield__input"
                  type="number" id="shiftSkip" name="shiftSkip"
                  pattern="-?[0-9]*(\.[0-9]+)?"
                  value="${this.configFixed &&
                    this.config.Cfg.Config.Shifts.Skip}"
                required>
                <small><i> Days to skip between shifts</i></small>
              </td>
            </tr>
            <tr>
              <td>
                ShiftMembers:
              </td>
              <td>
                <input class="mdl-textfield__input"
                  type="number" id="shiftMembers" name="shiftMembers"
                  pattern="-?[0-9]*(\.[0-9]+)?"
                  value="${this.configFixed &&
                      this.config.Cfg.Config.Shifts.ShiftMembers}"
                required>
                  <small><i> nr of members to schedule</i></small>
              </td>
            </div>
          <tr><td>Modifiers:</td>
            <td>
              ${this.fillModifiers()}
            </td>
          <tr><td>Generator:</td>
            <td>
              ${this.fillGenerators()}
            </td>
          </tr>
        </tbody>
      </table>
      `;
  }


  buildRotaMembers() {
    let rotaMembers = [];
    for (let i = 0; i < this.members.length; i++ ) {
      rotaMembers.push({
        ShiftName: this.members[i].Shift,
        Email: this.members[i].Email,
      });
    }
    return rotaMembers;
  }

  buildMembers() {
    let members = [];
    for (let i = 0; i < this.members.length; i++) {
      members.push({
        Name: this.members[i].Name,
        Email: this.members[i].Email,
        TZ: this.members[i].TZ,
      });
    }
    return members;
  }

  buildTime() {
    const inputTime = this.shadowRoot.getElementById('shiftStart').value;
    let hourMinute = inputTime.split(':');
    let dt = DateTime.fromObject({
      year: 2018,
      month: 9,
      day: 28,
      hour: Number(hourMinute[0]),
      minute: Number(hourMinute[1]),
      zone: constants.zone,
    });
    return dt;
  }

  buildOwners() {
    const inputOwners = this.shadowRoot.getElementById('owners').value;
    let splitOwners = inputOwners.split(',');
    for (let i = 0; i < splitOwners.length; i++) {
      splitOwners[i] = splitOwners[i].trim();
    }
    return splitOwners;
  }

  buildShifts() {
    let fixedShifts = [];
    for (let i = 0; i < this.shifts.length; i++) {
      fixedShifts.push({
        Name: this.shifts[i].Name,
        Duration: Duration.fromObject({hours: Number(this.shifts[i].Duration)})
          .as('milliseconds') * 10e5,
      });
    }
    return fixedShifts;
  }

  buildModifiers() {
    if (!this.modifiers) {
      return;
    }
    const modifiers = [];
    for (let i = 0; i < this.modifiers.length; i++) {
      if (this.shadowRoot.getElementById(`modifier-${i}`).checked) {
        modifiers.push(this.shadowRoot.getElementById(`modifier-${i}`).value);
      }
    }
    return modifiers;
  }

  buildAllDay() {
    if (!this.shifts ||
      this.shifts.length != 1 ||
      this.shifts[0].Duration != 24) {
      return false;
    }
    return this.shadowRoot.getElementById('fullDay').checked;
  }

  async buildConfig() {
    const configuration = {
      Config: {
        Name: this.shadowRoot.getElementById('name').value,
        Description: this.shadowRoot.getElementById('description').value,
        Calendar: this.shadowRoot.getElementById('calendar').value,
        Owners: this.buildOwners(),
        Email: {
          Subject:
            this.shadowRoot.getElementById('emailSubjectTemplate').value,
          Body:
            this.shadowRoot.getElementById('emailBodyTemplate').value,
          DaysBeforeNotify:
            Number(this.shadowRoot.getElementById('emailNotify').value),
          Enabled:
            this.shadowRoot.getElementById('emailEnable').checked,
        },
        ShiftsToSchedule:
          Number(this.shadowRoot.getElementById('shiftsToSchedule').value),
        Shifts: {
          StartTime: this.buildTime(),
          Length: Number(this.shadowRoot.getElementById('shiftLength').value),
          Skip: Number(this.shadowRoot.getElementById('shiftSkip').value),
          ShiftMembers: Number(this.shadowRoot.getElementById('shiftMembers')
            .value),
          Generator: this.shadowRoot.getElementById('shiftGenerator').value,
          Modifiers: this.buildModifiers(),
          FullDayEvents: this.buildAllDay(),
          Shifts: this.buildShifts(),
        },
        Expiration: Number(this.shadowRoot.getElementById('expiration').value),
      },
      Members: this.buildRotaMembers(),
    };
    const membersAndConfig = {
      Cfg: configuration,
      Members: this.buildMembers(),
    };
    if (await this.sendJSON(membersAndConfig)) {
      const rota = encodeURIComponent(membersAndConfig.Cfg.Config.Name);
      if (!this.configFixed) {
        await this.sleep(2000);
        window.location.replace(
          `/modifyrota?name=${rota}`
        );
      }
    }
  }

  sleep(ms) {
    return new Promise((resolve) => setTimeout(resolve, ms));
  }

  async sendJSON(cfg) {
    let url = '/createrota';
    if (this.configFixed) {
      url = '/modifyrota';
    }
    this.updateState =
        html`<div class="mdl-spinner mdl-js-spinner is-active"></div>`;
    try {
      const res = await fetch(url, {
        method: 'POST',
        body: JSON.stringify(cfg),
        headers: {
          'Content-Type': 'application/json',
        },
      });
      if (!res.ok) {
        throw res;
      }
      this.updateState = html`<small class="ok">(Rotation updated)</small>`;
      return true;
    } catch (err) {
      this.updateState = html`<small class="fail">${err.text()}</small>`;
      return false;
    }
  }

  fixConfig() {
    if (!this.config || this.configFixed) {
      return;
    }
    this.members = [];
    for (let i = 0; i < this.config.Members.length; i++) {
      this.members.push({
        Name: this.config.Members[i].Name,
        Email: this.config.Members[i].Email,
        TZ: this.config.Members[i].TZ,
        Shift: this.config.Cfg.Members[i].ShiftName,
      });
    }
    this.shifts = [];
    for (let i = 0; i < this.config.Cfg.Config.Shifts.Shifts.length; i++) {
      this.shifts.push({
        Name: this.config.Cfg.Config.Shifts.Shifts[i].Name,
        Duration: this.config.Cfg.Config.Shifts.Shifts[i].Duration
          / (3600 * 10e8),
      });
    }
    let dt = DateTime.fromISO(this.config.Cfg.Config.Shifts.StartTime)
      .setZone(constants.zone);
    this.config.Cfg.Config.Shifts.StartTime = dt.toFormat('HH:mm');
    this.configFixed = true;
    let owners = '';
    for (let i = 0; i < this.config.Cfg.Config.Owners.length; i++) {
      owners = this.config.Cfg.Config.Owners[i] + ', ' + owners;
    }
    this.config.Cfg.Config.Owners = owners;
  }

  render() {
    this.fixConfig();
    return html`
    ${unsafeHTML(constants.MaterialLight)}
  <style>
    .roInput {
      font-size: small;
      border: 0px solid;
      background-color: transparent;
    }
    .ok {
      color: green;
      background-color: transparent;
    }

    .fail {
      color: red;
      background-color: transparent;
    }
  </style>
  <form @submit="${() => {
    this.buildConfig();
    return false;
  }}" onsubmit="return false;" method="post">
  <div class="mdl-card mdl-cell mdl-cell--12-col mdl-shadow--4dp">
    <div class="mdl-card__title">
      <h2 class="mdl-card__title-text">Rotation configuration</h2>
    </div>
    <div class="mdl-card__supporting-text">
      ${this.rotaConfig()}
    </div>
  </div>
  <div class="mdl-card mdl-cell mdl-cell--12-col mdl-shadow--4dp">
    <div class="mdl-card__title">
      <h2 class="mdl-card__title-text">Shift configuration</h2>
    </div>
    <div class="mdl-card__supporting-text">
      ${this.shiftConfig()}
    </div>
  </div>
  <div class="mdl-card mdl-cell mdl-cell--12-col mdl-shadow--4dp">
    <div class="mdl-card__title">
      <h2 class="mdl-card__title-text">Shifts</h2>
    </div>
    <div class="mdl-card__supporting-text">
        ${this.shiftsList()}
    </div>
  </div>
  <div class="mdl-card mdl-cell mdl-cell--12-col mdl-shadow--4dp">
    <div class="mdl-card__title">
      <h2 class="mdl-card__title-text">Rotation members</h2>
    </div>
    <div class="mdl-card__supporting-text">
      ${this.memberConfig()}
    </div>
  </div>
  <br>
  <input type="submit"
    class="mdl-button mdl-js-button mdl-button--raised
      mdl-js-ripple-effect mdl-button--colored">
  <small>${this.updateState && this.updateState}</small>
</form>
    `;
  }
}

customElements.define('rota-create', RotaCreate);
