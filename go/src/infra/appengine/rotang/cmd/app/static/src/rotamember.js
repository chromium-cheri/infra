import {LitElement, html} from '@polymer/lit-element';
import {DateTime} from 'luxon';
import * as constants from './constants';

const MemberInfo = {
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

class RotaMember extends LitElement {
  static get properties() {
    return {
      Info: {type: MemberInfo},
      AddOOO: {},
      updateState: {},
      changed: {},
    };
  };

  constructor() {
    super();
    this.getJSON();
    this.AddOOO = false;
    this.changed = false;
  }

  async getJSON() {
    try {
      const res = await fetch('/memberjson');
      if (!res.ok) {
        throw res;
      }
      this.Info = await res.json();
      console.log(this.Info);
      this.datesFixed = false;
    } catch (err) {
      console.log(err);
    }
  }

  async sendJSON() {
    try {
      const res = await fetch('/memberjson', {
        method: 'POST',
        body: JSON.stringify(this.Info.Member),
        headers: {
          'Content-Type': 'application/json',
        },
      });
      if (!res.ok) {
        throw res;
      }
      this.updateState = html`<small class="ok">(OOO updated)</small>`;
    } catch (err) {
      console.log(err);
      this.updateState = html`<small class="fail">${err.text()}</small>`;
    }
  }

  rmOOO(idx) {
    this.Info.Member.OOO = this.Info.Member.OOO.slice(0, idx)
      .concat(this.Info.Member.OOO.slice(idx+1));
    this.changed = true;
    this.requestUpdate();
  }

  addOOO() {
    const from = DateTime.fromISO(this.shadowRoot.getElementById('from').value)
      .setZone(constants.zone).plus({days: 1}).startOf('day');
    const to = DateTime.fromISO(this.shadowRoot.getElementById('to').value)
      .setZone(constants.zone).plus({days: 2}).startOf('day');
    const duration = to.diff(from).milliseconds;
    const comment = this.shadowRoot.getElementById('comment').value;

    if (!this.Info) {
      console.log('no Info');
      return;
    }
    if (!this.Info.Member.OOO) {
      this.Info.Member.OOO = [];
    }
    this.Info.Member.OOO = [...this.Info.Member.OOO, {
      Start: from.setZone(constants.zone),
      Duration: duration * 10e6,
      Comment: comment,
    }];
    this.AddOOO = false;
    this.changed = true;
  }

  ooo() {
    const oooForm = html`
    <form>
      <table>
        <thead>
          <th align="left">From</th>
          <th align="left">To</th>
          <th align="left">Comment</th>
        </thead>
        <tbody>
          <td><input type="date" id="from"></td>
          <td><input type="date" id="to"></td>
          <td><input type="text" id="comment"></td>
          <td><button type="button" @click=${() => this.addOOO()}>Add</td>
        </tbody>
      </table>
    </form>
    `;
    if (!this.Info || !this.Info.Member.OOO) {
      return this.oooForm(oooForm);
    }
    return html`
      <table id="ooo" class="ooo">
        <thead>
          <th align="left">From</th>
          <th align="left">To</th>
          <th align="left">Comment</th>
        </thead>
        <tbody>
          ${this.Info.Member.OOO.map((ooo, idx) => html`
            <tr>
              <td>
                ${DateTime.fromISO(ooo.Start)
                    .setZone(constants.zone).toFormat(constants.timeFormat)}
              </td>
              <td>
                ${DateTime.fromISO(ooo.Start).setZone(constants.zone)
                    .plus(ooo.Duration/10e6).toFormat(constants.timeFormat)}
              </td>
              <td>${ooo.Comment}</td>
              <td>
                <button type="button" @click=${() =>
                    this.rmOOO(idx)}><small>&#x1F5D1;</small>
                </button>
              </td>
            </tr>
          `)}
        </tbody>
      </table>
      ${this.oooForm(oooForm)}
    `;
  }

  upcomingShifts() {
    if (!this.Info || !this.Info.Shifts) {
      return html`
        <b><i><small>none</small></i></b>
      `;
    }
    return html`
      <table id="shifts" class="ooo">
        <tbody>
          ${this.Info.Shifts.map((s) => html`
            <tr>
              <td><a href="/oncall/${s.Name}">${s.Name}</a></td>
              <td>
                ${DateTime.fromISO(s.Entries[0].StartTime)
    .setZone(constants.zone)
    .toFormat(constants.timeFormat)}
              </td>
            </tr>
          `)}
        </tbody>
      </table>
    `;
  }

  oooForm(form) {
    if (this.AddOOO) {
      return form;
    }
    return html`
    <a href="#!" @click="${() => {
    this.AddOOO = true;
  }}">+</a>
  `;
  }

  oooChanged() {
    if (!this.changed) {
      return;
    }
    return html`
      <button type="button" @click=${() => this.sendJSON()}>Update</button>
      <small>${this.updateState && this.updateState}</small>
    `;
  }

  render() {
    return html`
    <style>
      .ooo {
        font-size: small;
        border-collapse: collapse;
      }

      .ooo td, .oncallers th {
        border: 1px, solid #ddd;
        padding: 8px;
      }

      .ooo th {
        text-align: left;
      }

      .ooo tr:nth-child(even) {
        background-color: hsl(0, 0%, 95%);
      }

      .ok {
        color: green;
        background-color: transparent;
      }

      .fail {
        color: red;
        background-color: transparent;
      }
      };
    </style>
    ${this.Info && this.Info.Member.full_name}
    <br>
    <h4>OOO ${this.oooChanged()}</h4>
    ${this.ooo()}
    <h4>Upcoming Shifts</h4>
    ${this.upcomingShifts()}
    `;
  }
}

customElements.define('rota-member', RotaMember);
