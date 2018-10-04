import {LitElement, html} from '@polymer/lit-element';
import {DateTime} from 'luxon';

const timeFormat = 'y-MM-dd HH:mm ZZZZ';
const zone = 'America/Los_Angeles';
const Shifts = {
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

class ShiftGenerateElement extends LitElement {
  static get properties() {
    return {
      shifts: {type: Shifts},
      rota: {type: String},
      members: {type: Array},
    };
  }

  constructor() {
    super();
    this.datesFixed = false;
    this.generated = false;
  }


  toDateTime(ss) {
    for (let split of ss) {
      for (let shift of split.Shifts) {
        shift.StartTime = DateTime.fromISO(shift.StartTime.toString())
          .setZone(zone);
        shift.EndTime = DateTime.fromISO(shift.EndTime.toString())
          .setZone(zone);
      }
    }
  }

  generate() {
    const startElement = this.shadowRoot.getElementById('start').value;
    const numberElement = this.shadowRoot.getElementById('nrToSchedule').value;
    const generatorElement = this.shadowRoot.getElementById('generator').value;
    let formBody = new URLSearchParams;
    formBody.append('rota', this.rota);
    formBody.append('nrShifts', numberElement);
    formBody.append('startTime', startElement);
    formBody.append('generator', generatorElement);
    fetch('generate', {
      method: 'POST',
      body: formBody,
      headers: new Headers({
        'Content-type': 'application/x-www-form-urlencoded; charset=UTF-8',
      }),
    })
      .then((res) => {
        return res.json();
      })
      .then((res) => {
        this.shifts = res;
      }).catch((err) => {
        console.log(err);
      });

    this.datesFixed = false;
    this.generated = true;
  }

  sendJSON() {
    fetch('shiftsgenerate', {
      method: 'POST',
      body: JSON.stringify(this.shifts),
      headers: {
        'Content-Type': 'application/json',
      },
    })
      .catch((error) => console.error('Error', error));
    window.location.reload(true);
  }


  render() {
    if (!this.datesFixed) {
      if (this.shifts && this.shifts.SplitShifts &&
        this.shifts.SplitShifts.length > 0) {
        this.toDateTime(this.shifts.SplitShifts);
        this.datesFixed = true;
      }
    }
    return html`
      <style>
        .shifts {
          font-size: small;
          border-collapse: collapse;
        }

        .shifts td, .shifts th {
          border: 1px, solid #ddd;
          padding: 8px;
        }

        .shifts th {
          text-align: left;
        }

        .shifts tr:nth-child(even){background-color: hsl(0, 0%, 95%);};
      </style>
      <fieldset>
      <form>
        <table>
          <tbody>
            <tr>
              <td>StartDate:<input type="date" id="start"></td>
              <td>ShiftsToSchedule:<input type="number" id="nrToSchedule"></td>
              <td>Generator:<input type="text" id="generator" value="Fair"></td>
            </tr>
          </tbody>
        </table>
      </form>
      <button type="button" @click=${() => this.generate()}>Generate</button>
      ${this.generated ? html`
      <button type="button" @click=${() => this.sendJSON()}>Submit</button>`
    : html``}
      <form>
        ${this.shifts && this.shifts.SplitShifts &&
            this.shifts.SplitShifts.map((s, splitIdx) => html`
        <h4>${s.Name}</h4>
        <table class="shifts">
        <thead>
          <th>Oncallers</th>
          <th>Start</th>
          <th>End</th>
          <th>Comment</th>
        <thead>
        <tbody>
          ${s.Shifts.map((i, shiftIdx) => html`
          <tr>
            <td>
            <table>
            <tbody>
            <td>
            ${i.OnCall.map((oncall, oncallIdx) => html`
               <select name="shiftMember">
                <option value="${oncall.Email}">${oncall.Email}</option>
                ${s.Members.map((o) => html`
                  <option value=${o}>${o}</option>`
  )}
               </select>`
  )}
            </td>
            </tbody>
            </table>
            </td>
            <td>${i.StartTime.toFormat(timeFormat)}</td>
            <td>${i.EndTime.toFormat(timeFormat)}</td>
            <td>${i.Comment}</td>
          </tr>`
  )}
        </tbody>
        </table>`
            )}
      </form>
      </fieldset>
      `;
  }
}

customElements.define('rota-shift-generate', ShiftGenerateElement);
